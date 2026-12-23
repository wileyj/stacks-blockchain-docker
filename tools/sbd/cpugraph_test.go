package main

import (
	"strings"
	"testing"
)

// One busy bar doesn't flatten the CPU graph: it's scaled to the typical high, the busy bar is full
// and its value is named (owner, 2026-12-23)
func TestCPUGraphScale(t *testing.T) {
	bucketsIn := []float64{30, 35, 40, 45, 50, 35, 30, 40, 45, 50, 35, 125}
	top := typicalHigh(bucketsIn)
	if top != 50 {
		t.Fatalf("typical high %v, want 50", top)
	}
	g := []rune(sparklineTo(bucketsIn, 24, top))
	if g[len(g)-1] != '\u2588' || g[4] != '\u2588' {
		t.Errorf("the 125 bar and a 50 bar are full: %s", string(g))
	}
	if g[0] == '\u2581' {
		t.Errorf("30%% of a 50 top is above the bottom step, not flattened: %s", string(g))
	}
	if sparklineTo([]float64{0, 0}, 24, 0) != "\u2581\u2581" {
		t.Error("an idle hour draws empty bars")
	}
	// In the dashboard: the line names the peak
	m := uiFixture(t)
	m.cpuHist = newRing(histLen)
	m.cpuHist.add(0) // bars sit on boundaries from the first sample: each group of 30 is then one bar
	for _, v := range bucketsIn {
		for range blockBucket {
			m.cpuHist.add(v)
		}
	}
	var line string
	for _, l := range m.hostLines() {
		if strings.HasPrefix(l, "cpu ") {
			line = l
		}
	}
	if !strings.Contains(line, "125% (peak 125%)") {
		t.Errorf("cpu line: %q", line)
	}
}
