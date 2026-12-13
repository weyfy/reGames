package logicgrid

import "strconv"

// The hint's sentence: it names the cell by what its mark says ("So the owl eats plums.") and gives the reason:
// the number of the sentence it follows from, or the marks it follows from. hint_test.go reads these back and
// checks them against the board.

// lineName: "row" or "column", as the line shows on the page.
func lineName(ln line) string {
	if ln.row {
		return "row"
	}
	return "column"
}

// reason: the hint's sentences for a step: the reason, then "So <claim>." Each sentence keeps to 20 words and a
// hint to 3 sentences (TestHintWords, TestIfWords).
func reason(b *board, st step) string {
	so := ". So " + b.claim(st.I, st.M) + "."
	num := func() string { return strconv.Itoa(st.Clue + 1) }
	switch st.Why {
	case whyClue:
		return "Sentence " + num() + " shows that " + b.claim(st.I, st.M) + "."
	case whyBounds, whyEither:
		return "With the marks so far, sentence " + num() + " decides this cell" + so
	case whyLeft:
		return "Every other cell of this " + lineName(b.lines[st.A]) + " in the block has a cross" + so
	case whyTaken:
		return "This " + lineName(b.lines[st.A]) + " of the block has its tick already" + so
	case whyCarryTick, whyCarryCross:
		m := cross
		if st.Why == whyCarryTick {
			m = tick
		}
		return "The marks show that " + b.claim(st.A, tick) + ". They also show that " + b.claim(st.B, m) + so
	case whyVia:
		x, y := b.ends(st.I)
		if st.A == 0 {
			// Through the first group: "no animal is left that both lives in the red hut and eats plums".
			return "No " + b.w.Key + " is left that both " + b.says(x, true) + " and " + b.says(y, true) + so
		}
		return "No " + b.grp(st.A).Noun + " is left for both " + b.np(x) + " and " + b.np(y) + so
	}
	return ifReason(b, st)
}

// ifReason: a what-if in at most three short sentences the player can check: the first mark the try forces, then the
// rule that breaks, then the mark ("A tick here means that the fox eats nuts. Then sentence 5 breaks. So the owl does
// not eat plums."). A clash at once is the first sentence's own: "A cross here means that no food is left for the
// owl."
func ifReason(b *board, st step) string {
	f, tried := st.If, "A tick here means that "
	if st.Why == whyIfCross {
		tried = "A cross here means that "
	}
	so := ". So " + b.claim(st.I, st.M) + "."
	if f.depth == 0 {
		return tried + f.c.clause(b) + so
	}
	then := "Then "
	if f.depth > 1 {
		then = "Later, "
	}
	return tried + b.claim(f.first, f.fm) + ". " + then + f.c.clause(b) + so
}

// clause: a clash in words, as a clause of its own: "sentence 5 breaks". A line of crosses names its item and the
// other group in the puzzle's words: "no food is left for the owl", "no animal is left that eats plums".
func (c clash) clause(b *board) string {
	switch c.kind {
	case clashClue:
		return "sentence " + strconv.Itoa(c.at+1) + " breaks"
	case clashEmpty:
		ln := b.lines[c.at]
		if ln.other == 0 {
			return "no " + b.w.Key + " is left that " + b.says(ln.e, true)
		}
		return "no " + b.grp(ln.other).Noun + " is left for " + b.np(ln.e)
	}
	return "the one-each rule breaks" // two ticks in a line, or two ticks that join two items across a cross
}
