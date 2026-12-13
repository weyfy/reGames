package main

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"gamespaper/games/ghost"
	"gamespaper/games/wordchain"
)

// wordGames: the drivers of Word chain, Ghost and Word search (pack G22), and of the quiz (pack G27).
func wordGames(d map[string]driver) {
	people := []string{`{"mode":"two","lang":"de"}`, `{"mode":"two","lang":"en"}`}
	tablet := func() []string {
		var out []string
		for _, lang := range []string{"de", "en"} {
			for _, lv := range []int{1, 3} {
				out = append(out, fmt.Sprintf(`{"mode":"tablet","lang":"%s","level":%d}`, lang, lv))
			}
		}
		return out
	}
	d["wordchain"] = driver{opts: people, tablet: tablet(), keys: []string{"word", "none"}, max: 600, over: overField,
		cands: wordchainCands}
	d["ghost"] = driver{opts: people, tablet: tablet(), keys: []string{"letter", "doubt", "word", "none"}, max: 600,
		over: overField, cands: ghostCands}
	var so []string
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= 3; lv++ {
			so = append(so, fmt.Sprintf(`{"lang":"%s","level":%d}`, lang, lv))
		}
	}
	so = append(so, `{"lang":"en","level":2,"today":true}`)
	d["wordsearch"] = driver{opts: so, transient: []string{"hint", "status"}, keys: []string{"mark", "hint"}, max: 400,
		over: func(v view) bool { return v["solved"] == true }, cands: wordsearchCands}
	// The quiz: alone at each language and level, two on one tablet in both languages; against the tablet at
	// its lowest and highest strength. The view has no "over": the round ends in the phase "end".
	var quiz []string
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= 3; lv++ {
			quiz = append(quiz, fmt.Sprintf(`{"mode":"alone","lang":"%s","level":%d}`, lang, lv))
		}
		quiz = append(quiz, fmt.Sprintf(`{"mode":"two","lang":"%s","level":2}`, lang))
	}
	d["quiz"] = driver{opts: quiz, tablet: []string{`{"mode":"tablet","vs":1,"lang":"de","level":1}`,
		`{"mode":"tablet","vs":3,"lang":"en","level":3}`}, keys: []string{"pick", "next", "goon", "again"}, max: 300,
		over: func(v view) bool { return v["phase"] == "end" }, cands: quizCands}
}

// quizCands: on two tablets first the stamp of the room's bank (seldom an answer, which must be refused); while
// asked, one of the four answers (now and then a fifth that is not there) and on two tablets, once the own answer
// is in, seldom going on without the other; under the key Next (seldom a late answer);
// at the end another round, and a Next and an answer that must be refused.
func quizCands(v view, r *rand.Rand, step int) []string {
	var out []string
	switch v["phase"] {
	case "meet":
		// Two tablets meet: the page sends its bank's stamp (quiz.go, meet); one of another bank would end the
		// game in the phase apart, so none.
		if v["stamped"] != true {
			out = append(out, js(map[string]any{"bank": v["bank"]}))
		}
		out = append(out, rare(r, 8, `{"pick":0}`)...)
	case "ask":
		if num(v["mine"]) < 0 {
			for i := range 4 {
				out = append(out, fmt.Sprintf(`{"pick":%d}`, i))
			}
		}
		out = append(out, rare(r, 6, `{"pick":4}`)...)
		if v["mode"] == "linked" && v["otherDone"] != true {
			out = append(out, rare(r, 4, `{"goon":true}`)...)
		}
	case "key":
		out = append(out, `{"next":true}`)
		out = append(out, rare(r, 8, `{"pick":0}`)...)
	case "end":
		out = append(out, `{"again":true}`, `{"next":true}`, `{"pick":1}`, `{"goon":true}`)
	}
	return out
}

// wordchainCands: words that fit (from the list), now and then a wrong one, and seldom "I have none".
func wordchainCands(v view, r *rand.Rand, step int) []string {
	lang, _ := v["lang"].(string)
	need, _ := v["need"].(string)
	var used []string
	for _, w := range arr(v, "chain") {
		s, _ := w.(string)
		used = append(used, s)
	}
	var out []string
	fits := wordchain.Fits(lang, need, used, uint64(step))
	for _, w := range fits {
		out = append(out, js(map[string]string{"word": w}))
	}
	if len(used) > 0 {
		out = append(out, rare(r, 4, js(map[string]string{"word": used[r.IntN(len(used))]}))...) // used already
	}
	out = append(out, rare(r, 6, `{"word":"qqq"}`)...)
	out = append(out, rare(r, 12, `{"none":true}`)...)
	if len(fits) == 0 { // no word left that fits: the player taps "I have none"
		out = append(out, `{"none":true}`)
	}
	return out
}

// ghostCands: a letter that keeps the row a beginning, a bluff now and then, a doubt; when doubted, a word.
func ghostCands(v view, r *rand.Rand, step int) []string {
	lang, _ := v["lang"].(string)
	row, _ := v["row"].(string)
	alpha, _ := v["alpha"].(string)
	letters := []rune(alpha)
	if v["doubt"] == true {
		out := []string{js(map[string]string{"word": row + "zzz"})}
		if w := ghost.Shows(lang, row); w != "" {
			out = append(out, js(map[string]string{"word": w}))
		}
		return append(out, rare(r, 8, `{"none":true}`)...)
	}
	var out []string
	w := ghost.Shows(lang, row)
	if len([]rune(w)) > len([]rune(row)) {
		out = append(out, js(map[string]string{"letter": string([]rune(w)[len([]rune(row))])}))
	}
	if len(letters) > 0 {
		out = append(out, rare(r, 3, js(map[string]string{"letter": string(letters[r.IntN(len(letters))])}))...)
	}
	switch {
	case row != "" && w == "": // a bluff: no word begins with the row, so doubt it (or bluff on)
		out = append(out, `{"doubt":true}`)
		if len(letters) > 0 {
			out = append(out, js(map[string]string{"letter": string(letters[r.IntN(len(letters))])}))
		}
	case row != "":
		out = append(out, rare(r, 5, `{"doubt":true}`)...)
	}
	return append(out, rare(r, 30, `{"none":true}`)...)
}

// wordsearchCands: the place of a word not yet found (read from the square), its reverse, a wrong mark, a hint.
func wordsearchCands(v view, r *rand.Rand, step int) []string {
	n := num(v["size"])
	var grid []string
	for _, c := range arr(v, "grid") {
		s, _ := c.(string)
		grid = append(grid, s)
	}
	found := arr(v, "found")
	var out []string
	for i, w := range arr(v, "words") {
		if i < len(found) && found[i] == true {
			continue
		}
		s, _ := w.(string)
		if a, b, ok := findIn(grid, n, s); ok {
			if r.IntN(2) == 0 {
				a, b = b, a
			}
			out = append(out, fmt.Sprintf(`{"mark":[%d,%d]}`, a, b))
			break
		}
	}
	out = append(out, rare(r, 3, fmt.Sprintf(`{"mark":[%d,%d]}`, r.IntN(n*n+2)-1, r.IntN(n*n)))...)
	return append(out, rare(r, 8, `{"hint":true}`)...)
}

// findIn: the first and last cell of word w in the square, in any of the eight directions.
func findIn(grid []string, n int, w string) (int, int, bool) {
	ls := strings.Split(w, "")
	if len(grid) != n*n || len(ls) == 0 {
		return 0, 0, false
	}
	for y := range n {
		for x := range n {
			for _, s := range [8][2]int{{1, 0}, {0, 1}, {1, 1}, {-1, 1}, {-1, 0}, {0, -1}, {-1, -1}, {1, -1}} {
				ok := true
				for k, l := range ls {
					xx, yy := x+k*s[0], y+k*s[1]
					if xx < 0 || yy < 0 || xx >= n || yy >= n || grid[yy*n+xx] != l {
						ok = false
						break
					}
				}
				if ok {
					e := len(ls) - 1
					return y*n + x, (y+e*s[1])*n + x + e*s[0], true
				}
			}
		}
	}
	return 0, 0, false
}
