package main

import (
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// The sweep has one row per game: a tablet move for a game with a tablet seat, a new game for the others without
// Ways; a new game runs at most twice (two seeds).
func TestSweepRows(t *testing.T) {
	rows := map[string]measure{}
	for _, m := range sweep() {
		rows[m.name] = m
	}
	n := 0
	for _, d := range games() {
		switch {
		case slices.Contains(d.Ways, kit.WayTablet), slices.Contains(seatedWithoutWays, d.ID):
			if _, ok := rows["sweep-"+d.ID]; !ok {
				t.Errorf("no tablet move row for %s", d.ID)
			}
			n++
		case len(d.Ways) == 0:
			m, ok := rows["sweep-"+d.ID+"-new"]
			if !ok || m.runs != 2 {
				t.Errorf("no new game row with two runs for %s", d.ID)
			}
			n++
		}
	}
	if n != len(rows) {
		t.Errorf("%d rows for %d games", len(rows), n)
	}
}

// seatedWithoutWays is every game without Ways in which a table of tablet seats has a move at the start.
func TestSeatedWithoutWays(t *testing.T) {
	quiet()
	var got []string
	for _, d := range games() {
		if len(d.Ways) != 0 {
			continue
		}
	levels:
		for _, group := range tabletLevels() {
			for _, o := range group {
				if g, err := newGame(d, o.json, kit.Rand(1, 7)); err == nil && thinkOf(g) != nil {
					got = append(got, d.ID)
					break levels
				}
			}
		}
	}
	slices.Sort(got)
	want := slices.Sorted(slices.Values(seatedWithoutWays))
	if !slices.Equal(got, want) {
		t.Errorf("seatedWithoutWays is %v, the games are %v", want, got)
	}
}

// Three sweep rows run: a cheap tablet move (with its limit), a new puzzle (two runs of the three asked) and a
// game whose player acts first ("not measured" with the reason).
func TestSweepRuns(t *testing.T) {
	lines := runTable(t, "--only", "sweep-pig,sweep-sudoku-new,sweep-hearts", "--runs", "3")
	if len(lines) != 1+3+4 {
		t.Fatalf("lines: %q", lines)
	}
	checkFooter(t, lines)
	if name, _, runs, med, _, limit, flag := cols(t, lines[1]); name != "sweep-pig" || runs != "3" || med == "-" ||
		limit != "3000 dicecore.Limit" || flag != "" {
		t.Errorf("the tablet move: %q", lines[1])
	}
	if name, _, runs, med, _, _, flag := cols(t, lines[2]); name != "sweep-sudoku-new" || runs != "2" || med == "-" ||
		flag != "" || !strings.HasSuffix(lines[2], `level "hard"`) {
		t.Errorf("the new puzzle: %q", lines[2])
	}
	if name, _, runs, med, _, _, flag := cols(t, lines[3]); name != "sweep-hearts" || runs != "0" || med != "-" ||
		flag != "not measured" || !strings.Contains(lines[3], "the player acts first") {
		t.Errorf("the game the door can not drive: %q", lines[3])
	}
}
