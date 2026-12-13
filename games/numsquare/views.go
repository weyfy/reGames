package numsquare

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// The page tests (tools/qmltest/tst_<id>.qml) draw views the Go game wrote: tools/qmltest/views_<id>.js. Each
// game's TestQmlViews writes the file with NUMSQUARE_WRITE_VIEWS=1 and else fails when the file is not the
// views of this build.

// Player is what the scenes need of a game: its moves and its view.
type Player interface {
	Act(raw json.RawMessage) error
	View() any
}

// Scenes plays the scenes of a number square's page test: "fresh" (the smallest size, Gentle), "play" (the
// largest size, Strong: a third of the cells right, one wrong, notes in two cells, then Check), "hint" (the
// same and a hint) and "end" (the largest size solved). start makes a game from its options and a seed.
func Scenes(sizes []int, start func(opts string, seed uint64) (Player, *Board, error)) ([][2]string, error) {
	view := func(p Player) (string, error) {
		b, err := json.Marshal(p.View())
		return string(b), err
	}
	do := func(p Player, format string, a ...any) error {
		return p.Act(json.RawMessage(fmt.Sprintf(format, a...)))
	}
	small, large := sizes[0], sizes[len(sizes)-1]
	var out [][2]string
	add := func(name string, p Player) error {
		s, err := view(p)
		out = append(out, [2]string{name, s})
		return err
	}

	p, _, err := start(fmt.Sprintf(`{"size":%d,"level":"easy"}`, small), 1)
	if err != nil {
		return nil, err
	}
	if err := add("fresh", p); err != nil {
		return nil, err
	}

	p, b, err := start(fmt.Sprintf(`{"size":%d,"level":"hard"}`, large), 2)
	if err != nil {
		return nil, err
	}
	var empty []int
	for i, g := range b.Givens {
		if g == 0 {
			empty = append(empty, i)
		}
	}
	if len(empty) < 6 {
		return nil, errors.New("too few empty cells for the scenes")
	}
	third := len(empty) / 3
	for _, i := range empty[:third] {
		if err := do(p, `{"set":{"I":%d,"N":%d}}`, i, b.sol[i]); err != nil {
			return nil, err
		}
	}
	w := empty[third]
	if err := do(p, `{"set":{"I":%d,"N":%d}}`, w, int(b.sol[w])%large+1); err != nil {
		return nil, err
	}
	for _, i := range empty[third+1 : third+3] {
		for _, k := range []int{1, 2, large} {
			if err := do(p, `{"note":{"I":%d,"N":%d}}`, i, k); err != nil {
				return nil, err
			}
		}
	}
	if err := do(p, `{"check":true}`); err != nil {
		return nil, err
	}
	if err := add("play", p); err != nil {
		return nil, err
	}
	if err := do(p, `{"hint":true}`); err != nil {
		return nil, err
	}
	if err := add("hint", p); err != nil {
		return nil, err
	}

	p, b, err = start(fmt.Sprintf(`{"size":%d,"level":"easy"}`, large), 3)
	if err != nil {
		return nil, err
	}
	for i, g := range b.Givens {
		if g == 0 {
			if err := do(p, `{"set":{"I":%d,"N":%d}}`, i, b.sol[i]); err != nil {
				return nil, err
			}
		}
	}
	if !b.Solved() {
		return nil, errors.New("the end scene is not solved")
	}
	return out, add("end", p)
}

// CheckViews writes ../../tools/qmltest/views_<id>.js (NUMSQUARE_WRITE_VIEWS=1), or fails when it differs.
// A test calls it from its game's folder.
func CheckViews(id string, scenes [][2]string) error {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/" + id + "/views_test.go). Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, sc := range scenes {
		sb.WriteString("    \"" + sc[0] + "\": " + sc[1] + ",\n")
	}
	sb.WriteString("}\n")
	path := "../../tools/qmltest/views_" + id + ".js"
	if os.Getenv("NUMSQUARE_WRITE_VIEWS") == "1" {
		return os.WriteFile(path, []byte(sb.String()), 0o644)
	}
	have, err := os.ReadFile(path)
	if err != nil || string(have) != sb.String() {
		return fmt.Errorf("%s is not the views of this build; write it again: NUMSQUARE_WRITE_VIEWS=1", path)
	}
	return nil
}
