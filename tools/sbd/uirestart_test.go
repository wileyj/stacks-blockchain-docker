package main

import (
	"github.com/charmbracelet/x/ansi"
	"slices"
	"strings"
	"testing"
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
