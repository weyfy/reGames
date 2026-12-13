//go:build !race

package main

import (
	"fmt"
	"strings"

	"gamespaper/games/deephalls"
)

// Deep halls together (games/hallstogether) in the secrecy test. Before the end no view holds the dungeon
// number, the dice or the level's tick count; the map shows only tiles a hero has seen, a trap only once found,
// and the tiles in sight ('v') are exactly the shared sight, worked out here from the save with the sight of the
// game alone (deephalls.Sight, each hero's own reach): either hero sees it. A foe shows only on a tile in
// sight, where the save has it, and its trail only on a tile in sight too. Both tablets see the same map.
func hallsHidden(save, v view, seat int) ([]string, []string) {
	if s, _ := save["over"].(string); s != "" {
		return nil, nil
	}
	never := []string{`"rolls"`, `"levelTurn"`, `"fx"`}
	if num(v["seed"]) != 0 {
		never = append(never, fmt.Sprintf("a mark: the view shows dungeon %d before the end", num(v["seed"])))
	}
	m, _ := save["map"].(string)
	seen, _ := save["seen"].(string)
	n := deephalls.W * deephalls.H
	cells, lit := arr(v, "cells"), fmt.Sprint(v["lit"])
	if len(m) != n || len(seen) != n || len(cells) != n || len(lit) != n {
		return append(never, "a mark: the map, the seen tiles, the cells or the light have the wrong size"), nil
	}
	// The shared sight from the save: a tile is in sight when either hero sees it.
	sight := make([]bool, n)
	for _, x := range list(save["heroes"]) {
		h := obj(x)
		k, ok := deephalls.HeroOf(fmt.Sprint(h["kind"]))
		if !ok {
			return append(never, "a mark: a hero of an unknown kind in the save"), nil
		}
		for i, ok := range deephalls.Sight(m, deephalls.Pos{X: num(h["x"]), Y: num(h["y"])}, k.Sight) {
			sight[i] = sight[i] || ok
		}
	}
	foes := map[int]view{}
	for _, x := range list(save["foes"]) {
		f := obj(x)
		foes[(deephalls.Pos{X: num(f["x"]), Y: num(f["y"])}).Index()] = f
	}
	for i := range n {
		c := fmt.Sprint(cells[i])
		if len(c) != 4 {
			return append(never, fmt.Sprintf("a mark: cell %d is %q", i, c)), nil
		}
		if seen[i] != '1' {
			if c != "    " {
				never = append(never, fmt.Sprintf("a mark: tile %d nobody saw shows %q", i, c))
			}
			if lit[i] != '0' {
				never = append(never, fmt.Sprintf("a mark: tile %d nobody saw is lit", i))
			}
			continue
		}
		if c[0] == deephalls.TileTrap {
			never = append(never, fmt.Sprintf("a mark: tile %d shows a trap nobody found", i))
		}
		if (c[1] == 'v') != sight[i] {
			never = append(never, fmt.Sprintf("a mark: tile %d is %q in sight, the heroes' sight says %v", i, c[1], sight[i]))
		}
		if (lit[i] != '0') != sight[i] {
			never = append(never, fmt.Sprintf("a mark: tile %d has light %q, the heroes' sight says %v", i, lit[i], sight[i]))
		}
		if l := c[2]; l >= 'a' && l <= 'z' || l >= 'A' && l <= 'Z' {
			if f, ok := foes[i]; !sight[i] || !ok || int(strings.ToLower(string(l))[0]-'a') != num(f["kind"]) {
				never = append(never, fmt.Sprintf("a mark: tile %d shows foe %q out of sight or where the save has none", i, l))
			}
		}
		if c[3] == 'x' && !sight[i] {
			never = append(never, fmt.Sprintf("a mark: tile %d out of sight shows a trail", i))
		}
	}
	for _, x := range arr(v, "foes") {
		f := obj(x)
		p := deephalls.Pos{X: num(f["x"]), Y: num(f["y"])}
		if !p.In() || !sight[p.Index()] || foes[p.Index()] == nil || num(foes[p.Index()]["hp"]) != num(f["hp"]) {
			never = append(never, fmt.Sprintf("a mark: foe at %d,%d out of sight or not as saved", p.X, p.Y))
		}
		if fx, fy := num(f["fromX"]), num(f["fromY"]); fx >= 0 {
			if q := (deephalls.Pos{X: fx, Y: fy}); !q.In() || !sight[q.Index()] {
				never = append(never, fmt.Sprintf("a mark: a foe's trail from %d,%d out of sight", fx, fy))
			}
		}
	}
	return never, nil
}
