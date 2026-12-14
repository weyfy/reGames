//go:build !race

package main

// g30Hidden: the secrecy cases of pack G30. Durak: the hands of the other places and the stock but its face-up
// card under it (the trump card); a card a place took from the table is in its hand and hidden too. Gin: the
// stock and the card laid face down always; before a knock the other hand, but the cards it took from the open
// pile (both saw them).
func g30Hidden(cs map[string]hiddenCase, d map[string]driver) {
	cs["durak"] = hiddenCase{opts: []string{`{"mode":"linked","level":1}`, `{"mode":"linked","level":3,"seats":3}`, `{"mode":"linked","level":2,"seats":4}`},
		cands: d["durak"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			n := num(save["n"])
			me := 0
			if seat == 1 {
				me = n / 2
			}
			var never []string
			for q := 0; q < n; q++ {
				if q != me {
					never = append(never, quoted(list(list(save["hands"])[q]))...)
				}
			}
			if st := list(save["stock"]); len(st) > 1 {
				never = append(never, quoted(st[1:])...)
			}
			return never, nil
		}}
	cs["gin"] = hiddenCase{opts: []string{`{"mode":"linked","level":1,"goal":50}`, `{"mode":"linked","level":3,"goal":100}`},
		cands: d["gin"].cands, steps: 900,
		hidden: func(save, v view, seat int) ([]string, []string) {
			if save["over"] == true {
				return nil, nil
			}
			o := 1 - seat
			never := quoted(list(save["stock"]), list(save["down"]))
			if num(save["knocker"]) < 0 {
				picks := map[string]bool{}
				for _, c := range list(list(save["picks"])[o]) {
					picks[js(c)] = true
				}
				for _, c := range quoted(list(list(save["hands"])[o])) {
					if !picks[c] {
						never = append(never, c)
					}
				}
			}
			return never, nil
		}}
}
