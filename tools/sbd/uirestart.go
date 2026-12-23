package main

import (
	"slices"
	"strings"
)

// The dashboard's r key (owner, 2026-12-23): restart what needs it, the whole stack, or one service. "What
// needs it" is what the drift check lists: services started from an older configuration, and
// stacks-core when its settings changed. One service is sbd restart <service>: the config is rendered
// and checked first, and the rest keeps running.

const wholeStackPrompt = "Restart the stack? stacks-core is offline until it's back. y/N"

// restartPrompt says what a restart of these services does.
func restartPrompt(svcs []string) string {
	var names []string
	for _, s := range svcs {
		names = append(names, displayName(s))
	}
	p := "Restart " + strings.Join(names, ", ") + "? The config is rendered and checked first; the rest keeps running."
	switch {
	case slices.Contains(svcs, "stacks-blockchain"):
		p += "\nstacks-core stops cleanly (up to STACKS_SHUTDOWN_TIMEOUT) and restarts; the API and signer wait for it."
	case slices.Contains(svcs, "stacks-blockchain-api"):
		p += "\nstacks-core holds its tip while the API restarts, then catches up."
	case slices.Contains(svcs, "postgres"):
		p += "\nThe API stops first and starts again once postgres is healthy; stacks-core waits for it."
	}
	return p + "\ny/N"
}

// displayName is a service as the dashboard's text calls it.
func displayName(svc string) string {
	if n, ok := releaseName[svc]; ok {
		return n
	}
	return svc
}

// restartOffers: what needs it (when the drift check lists something), the whole stack, then each
// running service.
func (m *uiModel) restartOffers() []updateOffer {
	var offers []updateOffer
	if other, stale, pulled, settings, _ := m.driftState(); other == "" {
		need := slices.Concat(stale, pulled)
		slices.Sort(need)
		if settings && !slices.Contains(need, "stacks-blockchain") {
			need = append([]string{"stacks-blockchain"}, need...)
		}
		if len(need) > 0 {
			var names []string
			for _, s := range need {
				names = append(names, displayName(s))
			}
			offers = append(offers, updateOffer{label: "what needs it: " + strings.Join(names, ", "), args: need,
				prompt: restartPrompt(need), cmd: "restart", key: "d"})
		}
	}
	offers = append(offers, updateOffer{label: "the whole stack", prompt: wholeStackPrompt, cmd: "restart", key: "a"})
	for _, s := range m.shownServices() {
		if s.State != "running" {
			continue
		}
		offers = append(offers, updateOffer{label: displayName(s.Service), args: []string{s.Service},
			prompt: restartPrompt([]string{s.Service}), cmd: "restart"})
	}
	return offers
}

// command is the sbd command line an offer runs.
func (o updateOffer) command() []string {
	return append([]string{orDefault(o.cmd, "update")}, o.args...)
}
