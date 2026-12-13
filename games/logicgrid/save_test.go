package logicgrid

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/games/numsquare"
	"gamespaper/kit"
)

// edit: a save of a game in play with one change made to its fields.
func edit(t testing.TB, level string, change func(m map[string]any)) []byte {
	t.Helper()
	g := mk(t, level, 21)
	act(t, g, `{"use":0}`)
	markAct(t, g, 0, cross)
	data, _ := g.Save()
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	change(m)
	out, _ := json.Marshal(m)
	return out
}

// TestHostileSaves: a save is hostile input. Every field out of range, out of shape or in contradiction with the
// rest is refused, and so is a puzzle that is not one of its level: easier, harder, or with more than one answer.
func TestHostileSaves(t *testing.T) {
	cases := map[string]func(m map[string]any){
		"unknown field":     func(m map[string]any) { m["cheat"] = 1 },
		"level":             func(m map[string]any) { m["level"] = "huge" },
		"other level":       func(m map[string]any) { m["level"] = "medium" },
		"day":               func(m map[string]any) { m["day"] = "yesterday" },
		"world":             func(m map[string]any) { m["world"] = len(worlds) },
		"world below":       func(m map[string]any) { m["world"] = -1 },
		"groups short":      func(m map[string]any) { m["groups"] = []int{0, 1, 2} },
		"group twice":       func(m map[string]any) { m["groups"] = []int{0, 3, 3, 3} },
		"group order":       func(m map[string]any) { m["groups"] = []int{0, 3, 2, 1} },
		"key not first":     func(m map[string]any) { m["groups"] = []int{1, 2, 3, 0} },
		"group out":         func(m map[string]any) { m["groups"] = []int{0, 1, 2, 4} },
		"words short":       func(m map[string]any) { m["words"].([]any)[1] = []int{0, 1, 2} },
		"word twice":        func(m map[string]any) { m["words"].([]any)[1] = []int{0, 0, 1, 2} },
		"word out":          func(m map[string]any) { m["words"].([]any)[1] = []int{0, 1, 2, 5} },
		"answer twice":      func(m map[string]any) { m["answer"].([]any)[0] = []int{0, 0, 1, 2} },
		"answer out":        func(m map[string]any) { m["answer"].([]any)[0] = []int{0, 1, 2, 4} },
		"answer rows":       func(m map[string]any) { m["answer"] = m["answer"].([]any)[:2] },
		"answer other":      func(m map[string]any) { a := m["answer"].([]any)[0].([]any); a[0], a[1] = a[1], a[0] },
		"no sentences":      func(m map[string]any) { m["clues"], m["used"] = []any{}, []any{} },
		"used short":        func(m map[string]any) { m["used"] = []bool{} },
		"kind":              func(m map[string]any) { clue0(m)["kind"] = 99 },
		"kind below":        func(m map[string]any) { clue0(m)["kind"] = -1 },
		"items":             func(m map[string]any) { clue0(m)["it"] = []any{} },
		"item out":          func(m map[string]any) { clue0(m)["it"].([]any)[0] = map[string]int{"g": 0, "i": 9} },
		"item group":        func(m map[string]any) { clue0(m)["it"].([]any)[0] = map[string]int{"g": 7, "i": 0} },
		"gap":               func(m map[string]any) { clue0(m)["d"] = 3 },
		"too many":          func(m map[string]any) { many(m, 13) },
		"marks short":       func(m map[string]any) { m["marks"] = []int{0} },
		"mark":              func(m map[string]any) { m["marks"].([]any)[1] = 3 },
		"mark below":        func(m map[string]any) { m["marks"].([]any)[1] = -1 },
		"undo empty step":   func(m map[string]any) { m["undo"] = []any{[]any{}} },
		"undo cell":         func(m map[string]any) { m["undo"] = []any{[]any{map[string]int{"i": 999, "was": 0}}} },
		"undo mark":         func(m map[string]any) { m["undo"] = []any{[]any{map[string]int{"i": 0, "was": 5}}} },
		"undo long step":    func(m map[string]any) { m["undo"] = []any{steps(8)} },
		"undo too long":     func(m map[string]any) { m["undo"] = undoList(numsquare.MaxUndo + 1) },
		"mistakes below":    func(m map[string]any) { m["mistakes"] = -1 },
		"mistakes above":    func(m map[string]any) { m["mistakes"] = numsquare.MaxCount + 1 },
		"hints below":       func(m map[string]any) { m["hints"] = -1 },
		"hints above":       func(m map[string]any) { m["hints"] = numsquare.MaxCount + 1 },
		"not json":          nil,
		"one sentence less": func(m map[string]any) { m["clues"], m["used"] = m["clues"].([]any)[1:], m["used"].([]any)[1:] },
	}
	for name, change := range cases {
		var data []byte
		if change == nil {
			data = []byte(`{"level":`)
		} else {
			data = edit(t, "hard", change)
		}
		if _, err := load(data); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	if _, err := load(edit(t, "hard", func(map[string]any) {})); err != nil {
		t.Fatalf("the unchanged save: %v", err)
	}
}

func clue0(m map[string]any) map[string]any { return m["clues"].([]any)[0].(map[string]any) }

func many(m map[string]any, n int) {
	c := m["clues"].([]any)
	for len(c) < n {
		c = append(c, c[0])
	}
	m["clues"], m["used"] = c, make([]bool, n)
}

func steps(n int) []any {
	var u []any
	for i := range n {
		u = append(u, map[string]int{"i": i, "was": 0})
	}
	return u
}

func undoList(n int) []any {
	var u []any
	for range n {
		u = append(u, steps(1))
	}
	return u
}

// TestWrongLevelRefused: a save whose sentences make an easier puzzle than its level (every "is" of the answer)
// or a harder one (a Strong puzzle cannot pass as Fair, the shapes differ, so a Fair one with a sentence taken
// away that leaves one answer but needs a what-if) does not load; the puzzle of the level does.
func TestWrongLevelRefused(t *testing.T) {
	g := mk(t, "medium", 22)
	b := g.b
	var easy []clue
	for x := 0; x < b.k-1; x++ {
		for h := 1; h < b.n; h++ {
			easy = append(easy, clue{Kind: kIs, It: []el{{0, x}, {h, b.has[h][x]}}})
		}
	}
	tooEasy := *g
	tooEasy.Clues, tooEasy.Used = easy, make([]bool, len(easy))
	data, _ := json.Marshal(&tooEasy)
	if _, err := load(data); err == nil || !strings.Contains(err.Error(), "level") {
		t.Fatalf("an easier puzzle loaded as Fair: %v", err)
	}
	data, _ = g.Save()
	if _, err := load(data); err != nil {
		t.Fatal(err)
	}
	harder := 0
	for _, p := range puzzles(t, "medium") {
		g := fresh(p.b, "medium", "")
		for i := range g.Clues {
			h := *g
			h.Clues = append(append([]clue{}, g.Clues[:i]...), g.Clues[i+1:]...)
			h.Used = make([]bool, len(h.Clues))
			hb := *p.b
			hb.clues = h.Clues
			if hb.count(2) != 1 {
				continue
			}
			harder++
			data, _ := json.Marshal(&h)
			if _, err := load(data); err == nil || !strings.Contains(err.Error(), "level") {
				t.Fatalf("a harder puzzle loaded as Fair: %v", err)
			}
		}
	}
	if harder == 0 {
		t.Fatal("no harder puzzle was tried")
	}
	t.Logf("%d harder puzzles refused", harder)
}

// FuzzLoad: no save makes load panic, and every save it takes gives a view and saves again to a save it takes.
func FuzzLoad(f *testing.F) {
	for i, level := range levels {
		g := mk(f, level, uint64(30+i))
		markAct(f, g, 1, tick)
		data, _ := g.Save()
		f.Add(data)
	}
	f.Add([]byte(`{"level":"easy"}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		g, err := load(data)
		if err != nil {
			return
		}
		g.View()
		out, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(out); err != nil {
			t.Fatalf("a loaded save saves to one that does not load: %v", err)
		}
		_ = g.Act(json.RawMessage(`{"hint":true}`))
		_ = g.Act(json.RawMessage(`{"undo":true}`))
	})
}

// TestNewOptions: New takes a level and today, and refuses the rest.
func TestNewOptions(t *testing.T) {
	for _, o := range []string{`{"level":"giant"}`, `{"size":3}`, `[]`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s was taken", o)
		}
	}
	g, err := Def().New(json.RawMessage(`{}`), kit.Rand(1, 1))
	if err != nil || g.(*state).Level != "easy" {
		t.Fatalf("the default: %v", err)
	}
}
