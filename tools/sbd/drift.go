package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What runs vs what the checkout would start (owner, 2026-12-10). The header names the checkout's commit;
// the commit a stack was started from isn't recorded anywhere (a compose label with it would recreate
// every container on each pull). Instead sbd ui asks compose itself: `docker compose up -d --dry-run`
// changes nothing and reports each container it would recreate, by compose's own rules (comparing
// `config --hash` with the containers' labels disagreed with them). Also checked:
//   - the templates and overrides the config job renders from, against stacks-core's start time: a newer
//     one is a Config.toml the node hasn't loaded yet;
//   - the .env values the config job renders: its container's config-hash label against `config --hash
//     config`. Not the dry run: the job is built (pull_policy: build), so a dry run always says it would
//     recreate it (owner, 2026-12-22: "settings changed" right after an update). The hash covers its
//     resolved environment, so it differs exactly when a value it renders changed;
//   - the checkout the containers were started from, when it isn't this one.

var upDryRunArgs = []string{"compose", "--progress", "json", "up", "-d", "--dry-run"}

var configHashArgs = []string{"compose", "config", "--hash", "config"}

// oneShot are the jobs `up` runs once: recreating one isn't a stale service.
var oneShot = []string{"config", "config-check", "signer-config-check", "build-indexes"}

// driftMsg is the checkout's view: the containers `up` would recreate, and when a template or override
// last changed.
type driftMsg struct {
	recreate   []string // container names
	settingsAt time.Time
	configHash string // what the config job's container would be labelled with now
	env        *Env   // .env as it is now, re-read each time (it may have been edited since sbd ui started)
}

func collectDrift(c *Ctx) driftMsg {
	var m driftMsg
	if env, err := LoadEnv(filepath.Join(c.Dir, ".env")); err == nil {
		m.env = env
	}
	if out, err := c.Docker.Output(configHashArgs); err == nil {
		if f := strings.Fields(string(out)); len(f) == 2 && f[0] == "config" {
			m.configHash = f[1]
		}
	}
	if r, ok := c.Docker.(stderrReader); ok {
		out, _ := r.Stderr(upDryRunArgs)
		for _, l := range strings.Split(string(out), "\n") {
			var ev struct{ ID, Text string }
			if json.Unmarshal([]byte(l), &ev) == nil && ev.Text == "Recreate" && strings.HasPrefix(ev.ID, "Container ") {
				if name := strings.TrimPrefix(ev.ID, "Container "); !slices.Contains(m.recreate, name) {
					m.recreate = append(m.recreate, name)
				}
			}
		}
	}
	net := c.Value("NETWORK")
	// The rendered files too: the config job rewrites them only when their content changes, so a newer
	// one is a config stacks-core hasn't loaded (e.g. re-rendered by an up that added a profile)
	for _, f := range []string{"Config.toml.sample", "Config.deployment.toml", "Config.overrides.toml", "Signer.toml.sample",
		"Signer.overrides.toml", "Config.toml", "Signer.toml"} {
		if fi, err := os.Stat(filepath.Join(c.Dir, "conf", net, f)); err == nil && fi.ModTime().After(m.settingsAt) {
			m.settingsAt = fi.ModTime()
		}
	}
	return m
}

// label reads one label from compose ps's "k=v,k=v" Labels.
func label(labels, key string) string {
	for _, kv := range strings.Split(labels, ",") {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// driftProblems: a stack started from another checkout, services compose would recreate, and node
// settings newer than the running node.
// driftState is what the drift check found: the checkout the stack was started from when it isn't this
// one, the services up would recreate (stale), whether stacks-core's settings changed since it started,
// and the pins set back below what runs (left out of stale: recreating them would downgrade).
//
// pulled are the running services on an older image than their tag now names: compose would recreate them
// too, but nothing in their configuration changed, so they're kept apart from stale.
func (m *uiModel) driftState() (otherCheckout string, stale, pulled []string, settings bool, downs []pinDown) {
	// Every container, not only the shown ones: the dashboard hides the one-shot jobs, config included
	for _, s := range m.svcs {
		if dir := label(s.Labels, "com.docker.compose.project.working_dir"); s.State == "running" && dir != "" && m.c.Dir != "" &&
			filepath.Clean(dir) != filepath.Clean(m.c.Dir) {
			return dir, nil, nil, false, nil
		}
		if s.Service == "config" {
			if have := label(s.Labels, "com.docker.compose.config-hash"); have != "" && m.drift.configHash != "" && have != m.drift.configHash {
				settings = true
			}
			continue
		}
		if !slices.Contains(m.drift.recreate, s.Name) {
			continue
		}
		switch {
		case slices.Contains(oneShot, s.Service), s.State != "running", s.ImagePulled:
		default:
			stale = append(stale, s.Service)
		}
	}
	// A pin set back below the running version: up would downgrade it, which can fail on migrated data
	var up []Container
	for _, s := range m.svcs {
		up = append(up, Container{Service: s.Service, State: s.State, Image: s.Image})
	}
	downs = pinDowngrades(m.drift.env, up)
	for _, d := range downs {
		stale = slices.DeleteFunc(stale, func(s string) bool { return s == updatables[d.name].service })
	}
	slices.Sort(stale)
	for _, s := range m.svcs {
		if s.ImagePulled && s.State == "running" && !slices.Contains(oneShot, s.Service) {
			pulled = append(pulled, s.Service)
		}
	}
	slices.Sort(pulled)
	for _, s := range m.shownServices() {
		if s.Service == "stacks-blockchain" && s.State == "running" && !s.Started.IsZero() && m.drift.settingsAt.After(s.Started) {
			settings = true
		}
	}
	return "", stale, pulled, settings, downs
}

func (m *uiModel) driftProblems(add func(lv int, format string, a ...any)) {
	other, stale, pulled, settings, downs := m.driftState()
	if other != "" {
		add(lvWarn, "the stack was started from another checkout: %s", other)
		return
	}
	for _, d := range downs {
		add(lvBad, "%s. Going back can fail on data the newer version migrated: put the pin back (sbd env set %s=%s), "+
			"or, to downgrade anyway, sbd update %s=%s --allow-downgrade", d, d.key, d.have, d.name, d.pin)
	}
	if len(stale) > 0 {
		hint := `press "r" to restart just these`
		if slices.Contains(stale, "stacks-blockchain") {
			hint += "; stacks-core stops cleanly first, up to STACKS_SHUTDOWN_TIMEOUT"
		}
		add(lvWarn, "started from an older configuration: %s (%s)", strings.Join(stale, ", "), hint)
	}
	for _, s := range pulled {
		img := s
		if i := slices.IndexFunc(m.svcs, func(x uiService) bool { return x.Service == s }); i >= 0 {
			img = m.svcs[i].Image
		}
		add(lvWarn, `%s runs an older %s image than the one pulled since: press "r" to restart it`, s, img)
	}
	if settings {
		add(lvWarn, `stacks-core's settings changed since it started: press "r" to restart just stacks-core and load them`)
	}
}
