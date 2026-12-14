package main

import (
	"fmt"
	"math/rand/v2"
)

// gamebookDriver: the gamebook (pack G28) read at random, alone and taking turns, in both languages. On a page
// each choice shown, seldom a page back, a bookmark of a chapter reached, a choice that is not there or Again
// before an ending (both refused). The reading is over at an ending: there Again and the bookmarks still go,
// a choice and a page back are refused.
func gamebookDriver(d map[string]driver) {
	opts := []string{`{}`, `{"lang":"en"}`, `{"lang":"de","names":["Anna","Ben"]}`,
		`{"lang":"en","names":["Anna","Ben","Cleo","Dan"]}`}
	d["gamebook"] = driver{opts: opts, keys: []string{"a", "i", "from", "n"}, max: 600,
		over: func(v view) bool { return v["end"] != nil }, cands: gamebookCands}
}

func gamebookCands(v view, r *rand.Rand, step int) []string {
	if v["end"] != nil {
		return []string{`{"a":"again","from":"chapter"}`, `{"a":"again","from":"start"}`, `{"a":"pick","i":0}`,
			`{"a":"back"}`, `{"a":"again","from":"middle"}`}
	}
	var out []string
	for _, c := range arr(v, "choices") {
		if m, ok := c.(map[string]any); ok {
			out = append(out, fmt.Sprintf(`{"a":"pick","i":%d}`, num(m["i"])))
		}
	}
	if v["back"] == true {
		out = append(out, rare(r, 6, `{"a":"back"}`)...)
	}
	for _, c := range arr(v, "chapters") {
		if m, ok := c.(map[string]any); ok {
			out = append(out, rare(r, 30, fmt.Sprintf(`{"a":"chapter","n":%d}`, num(m["n"])))...)
		}
	}
	for _, bad := range []string{`{"a":"pick","i":99}`, `{"a":"again","from":"start"}`, `{"a":"chapter","n":99}`} {
		out = append(out, rare(r, 8, bad)...)
	}
	return out
}
