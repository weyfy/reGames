package main

import (
	"fmt"
	"math/rand/v2"

	"gamespaper/games/dominoes"
	"gamespaper/games/liarsdice"
	"gamespaper/games/sudoku"
	"gamespaper/games/sudokurace"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// playDrivers: the drivers of the play test, the three games below with them. The actor, the server storm
// and the fuzz test keep drivers() alone, so the actor plays these three as before.
func playDrivers() map[string]driver {
	d := drivers()
	seatedDrivers(d)
	return d
}

// noPause drops every wait of a tablet player for the eye: the play tests play thousands of steps.
func noPause() {
	table.Pause, cards.Pause = 0, 0
	dominoes.NoWait()
	liarsdice.NoWait()
	sudokurace.NoWait()
}

// seatedDrivers: the three games for two tablets that came with their own tests (pack T6). Each plays seat 0
// against the tablet, or seat 0 alone on two tablets where it can end the game by itself (Sudoku race). The
// candidates are the seat's own (seatCands) and some the game must refuse. Next starts a new match or race
// once the match is over, so it is no candidate at the end (the play test takes nothing there but Again).
func seatedDrivers(d map[string]driver) {
	sc := seatCands()
	phaseOver := func(v view) bool { return v["phase"] == "over" }
	noNext := func(v view, out []string) []string {
		if !phaseOver(v) {
			return out
		}
		var keep []string
		for _, c := range out {
			if c != `{"next":true}` {
				keep = append(keep, c)
			}
		}
		return keep
	}
	d["dominoes"] = driver{nextMatch: true, max: 3000, over: phaseOver, keys: []string{"play", "draw", "pass", "next"},
		opts:   []string{`{"mode":"tablet","level":2,"target":50}`},
		tablet: []string{`{"mode":"tablet","level":1,"target":50}`, `{"mode":"tablet","level":3,"target":100}`},
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append(sc["dominoes"](v, r, step), `{"play":{"t":28,"end":0}}`, `{"play":{"t":0,"end":2}}`,
				fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, r.IntN(28), r.IntN(2)))
			return noNext(v, out)
		}}
	d["liarsdice"] = driver{nextMatch: true, max: 3000, over: phaseOver, keys: []string{"bid", "call", "next"},
		opts:   []string{`{"mode":"tablet","level":2}`},
		tablet: []string{`{"mode":"tablet","level":1}`, `{"mode":"tablet","level":3}`},
		cands: func(v view, r *rand.Rand, step int) []string {
			out := append(sc["liarsdice"](v, r, step), `{"bid":{"q":0,"f":3}}`, `{"bid":{"q":1,"f":7}}`, `{"bid":{"q":99,"f":2}}`,
				fmt.Sprintf(`{"bid":{"q":%d,"f":%d}}`, 1+r.IntN(4), 1+r.IntN(6)))
			return noNext(v, out)
		}}
	// Against the tablet its cells come by the race's clock: noPause makes each wait pass at once on that clock
	// (sudokurace.NoWait), so the tablet plays at its lowest and highest pace. On two tablets seat 0 races alone.
	// The player knows the solution and sets a right number now and then.
	d["sudokurace"] = driver{nextMatch: true, race: true, max: 3000, over: phaseOver, keys: []string{"set", "note", "next"},
		opts:   []string{`{"mode":"linked","level":"easy"}`, `{"mode":"linked","level":"hard"}`},
		tablet: []string{`{"mode":"tablet","level":"easy","pace":1}`, `{"mode":"tablet","level":"hard","pace":3}`},
		cands: func(v view, r *rand.Rand, step int) []string {
			out := noNext(v, append(sc["sudokurace"](v, r, step), `{"set":{"i":81,"n":1}}`, `{"note":{"i":0,"n":10}}`))
			var grid [81]int8
			for i, x := range arr(v, "givens") {
				grid[i] = int8(num(x))
			}
			sol, n := sudoku.Solve(grid, 2)
			cells := arr(v, "cells")
			for k := 0; k < 3 && n == 1; k++ {
				if i := r.IntN(81); grid[i] == 0 && len(cells) == 81 && num(cells[i]) != int(sol[i]) {
					out = append(out, fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, sol[i]))
				}
			}
			for i := range 81 { // the first wrong or empty cell always, so the race ends
				if n == 1 && grid[i] == 0 && len(cells) == 81 && num(cells[i]) != int(sol[i]) {
					out = append(out, fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, sol[i]))
					break
				}
			}
			return out
		}}
}
