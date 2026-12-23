package main

import (
	"errors"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"slices"
	"strings"
	"testing"
	"time"
)

// r offers what needs it (from the drift check) first, then the whole stack, then each running service
// (owner, 2026-12-23: restart stacks-core from the dashboard instead of a shell)
func TestRestartOffers(t *testing.T) {
	m := uiFixture(t)
	o := m.restartOffers()
	if o[0].key != "a" || o[0].args != nil || o[0].prompt != wholeStackPrompt {
		t.Fatalf("nothing needs it: the whole stack first: %+v", o[0])
	}
	var labels []string
	for i, x := range o {
		labels = append(labels, menuKey(o, i)+") "+x.label)
	}
	got := strings.Join(labels, " ")
	if !strings.Contains(got, "a) the whole stack 1) ") || strings.Contains(got, "seed") || strings.Contains(got, "stacks-signer") {
		t.Errorf("running services only, numbered from 1: %s", got)
	}
	// stacks-core's settings changed: d restarts just it
	for i := range m.svcs {
		if m.svcs[i].Service == "stacks-blockchain" {
			m.drift.settingsAt = m.svcs[i].Started.Add(1)
		}
	}
	o = m.restartOffers()
	if o[0].key != "d" || !slices.Equal(o[0].command(), []string{"restart", "stacks-blockchain"}) ||
		!strings.Contains(o[0].label, "what needs it: stacks-core") || !strings.Contains(o[0].prompt, "stops cleanly") {
		t.Fatalf("settings changed: %+v", o[0])
	}
	if o[1].key != "a" || menuKey(o, 2) != "1" {
		t.Errorf("keys: %s %s", menuKey(o, 1), menuKey(o, 2))
	}
	// The keys: r, d, y runs sbd restart stacks-blockchain
	m.key("r")
	menu := ansi.Strip(strings.Join(chooserLines(m.menuTitle, m.choosing), "\n"))
	if m.menuTitle != "Restart which?" || !strings.HasPrefix(menu, "Restart which?\n  d    what needs it: stacks-core\n  a    the whole stack\n  1    ") ||
		!strings.HasSuffix(menu, "\n  esc  cancel") {
		t.Fatalf("menu:\n%s", menu)
	}
	m.key("d")
	if m.confirm != "u" || !slices.Equal(m.pending.command(), []string{"restart", "stacks-blockchain"}) {
		t.Fatalf("d: %q %v", m.confirm, m.pending.command())
	}
	if _, cmd := m.key("y"); cmd == nil {
		t.Error("y runs nothing")
	}
	// An update offer still runs sbd update
	if c := (updateOffer{args: []string{"node=4.1.1"}}).command(); !slices.Equal(c, []string{"update", "node=4.1.1"}) {
		t.Errorf("update: %v", c)
	}
}

// A newer image pulled for a running container's tag (owner, 2026-12-23: postgres showed "f9cf3e…" in
// VERSION): show the tag with *, say why it needs a restart, and offer it under "what needs it"
func TestImagePulled(t *testing.T) {
	d := &fakeDocker{
		ps: `{"Service":"postgres","Name":"postgres","State":"running","Image":"sha256:f9cf3e1f0066f0eb0c48707d864f0ac5941e9ff454a072077d97a4d278d07d73"}
{"Service":"stacks-blockchain","Name":"stacks-blockchain","State":"running","Image":"ghcr.io/stacks-network/stacks-core:4.1.1"}`,
		inspect: `[{"Name":"/postgres","Config":{"Image":"postgres:17-alpine"}},{"Name":"/stacks-blockchain","Config":{"Image":"ghcr.io/stacks-network/stacks-core:4.1.1"}}]`,
	}
	svcs, err := collectServices(d)
	if err != nil || len(svcs) != 2 {
		t.Fatal(err, svcs)
	}
	if svcs[0].Image != "postgres:17-alpine" || !svcs[0].ImagePulled || svcs[1].ImagePulled {
		t.Fatalf("%+v", svcs)
	}
	m := uiFixture(t)
	m.svcs = svcs
	m.drift.recreate = []string{"postgres"} // compose would recreate it, for the newer image
	var got []string
	m.driftProblems(func(_ int, f string, a ...any) { got = append(got, fmt.Sprintf(f, a...)) })
	all := strings.Join(got, " | ")
	if !strings.Contains(all, `postgres runs an older postgres:17-alpine image than the one pulled since: press "r" to restart it`) ||
		strings.Contains(all, "older configuration") {
		t.Errorf("%s", all)
	}
	if o := m.restartOffers(); o[0].key != "d" || !slices.Equal(o[0].args, []string{"postgres"}) {
		t.Errorf("what needs it: %+v", o[0])
	}
	m.w, m.h = 100, 40
	if out := ansi.Strip(m.render()); !strings.Contains(out, "postgres               17*") {
		t.Errorf("VERSION:\n%s", out)
	}
}

// After an action, the drift measured before it is dropped and measured again
func TestActionRedrifts(t *testing.T) {
	m := uiFixture(t)
	m.c.Docker = &dryRunDocker{}
	m.drift.recreate = []string{"postgres"}
	_, cmd := m.Update(actionMsg{name: "restart postgres"})
	if m.drift.recreate != nil || cmd == nil {
		t.Fatalf("recreate %v, cmd %v", m.drift.recreate, cmd)
	}
	if _, ok := cmd().(driftMsg); !ok {
		t.Error("the command doesn't measure the drift again")
	}
}

// A confirmation leaves the footer after statusTTL; an error stays until the next key (owner, 2026-12-23)
func TestStatusClears(t *testing.T) {
	m := uiFixture(t)
	start := m.now
	m.Update(actionMsg{name: "restart postgres"})
	if m.status != "sbd restart postgres: done" {
		t.Fatalf("status %q", m.status)
	}
	m.Update(clockMsg(start.Add(statusTTL - time.Second)))
	if m.status == "" {
		t.Error("cleared too soon")
	}
	m.Update(clockMsg(start.Add(statusTTL)))
	if m.status != "" {
		t.Errorf("still there after %s: %q", statusTTL, m.status)
	}
	m.now = start
	m.Update(actionMsg{name: "restart postgres", err: errors.New("exit status 1")})
	m.Update(clockMsg(start.Add(time.Hour)))
	if m.status != "sbd restart postgres: exit status 1" {
		t.Errorf("an error left on its own: %q", m.status)
	}
	m.key("w")
	if m.status != "" {
		t.Errorf("an error stays after a key: %q", m.status)
	}
}
