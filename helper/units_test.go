package main

import (
	"os"
	"regexp"
	"testing"
)

// sameForOne: units whose one reads like their many, so they need no singular: "1 right", "8 right" (the quiz).
var sameForOne = map[string]bool{"right": true}

// TestBestUnitsSingular: every unit a best is counted in has its singular on the end card and in the records,
// so one of it reads "1 hint", not "1 hints"; a unit of sameForOne reads the same for one on both.
func TestBestUnitsSingular(t *testing.T) {
	src, err := os.ReadFile("../shell/EndCard.qml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)const one = \{(.*?)\}`).FindSubmatch(src)
	if m == nil {
		t.Fatal("EndCard.qml: the table of singulars (const one) is gone")
	}
	known := map[string]bool{}
	for _, k := range regexp.MustCompile(`"([^"]+)":\s*"[^"]+"`).FindAllSubmatch(m[1], -1) {
		known[string(k[1])] = true
	}
	for id, r := range bestRules {
		if sameForOne[r.unit] {
			if known[r.unit] || bestText(1, r.unit) != "1 "+r.unit {
				t.Errorf("%s: a best of one in %q has a singular of its own; take it out of sameForOne", id, r.unit)
			}
			continue
		}
		if r.unit != "" && !known[r.unit] {
			t.Errorf("%s: a best in %q has no singular on the end card (shell/EndCard.qml, amount)", id, r.unit)
		}
		if r.unit != "" && bestText(1, r.unit) == "1 "+r.unit {
			t.Errorf("%s: a best of one in %q reads %q in the records (bestText)", id, r.unit, bestText(1, r.unit))
		}
	}
}

// The gamebook's best (pack G28) in the records: one ending, two endings.
func TestBestEndings(t *testing.T) {
	for n, want := range map[int]string{0: "0 endings", 1: "1 ending", 2: "2 endings", 12: "12 endings"} {
		if got := bestText(n, "endings"); got != want {
			t.Errorf("bestText(%d, endings) = %q, want %q", n, got, want)
		}
	}
}
