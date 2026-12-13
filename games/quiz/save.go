package quiz

import (
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"gamespaper/kit"
)

// errOld is the answer to a save whose questions the bank no longer has, or no longer has on the save's level (a
// newer app made a new bank, and the levels move with the fame of the facts). It is a notice for the player, no
// broken save (kit.Notice): the helper shows these words, starts a new round and keeps no .bad file.
const errOld = "This quiz was made with older questions. A new one starts."

// oldQuestions is the error of errOld. The quiz uses kit.Notice for this case and for nothing else.
func oldQuestions() error { return kit.Notice(errOld) }

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.Past = knownPast(g.Past)
	g.rnd = kit.Rand(g.Seed, uint64(time.Now().UnixNano()))
	return g, nil
}

// knownPast drops from the earlier rounds the questions the bank no longer has (a newer bank; review BE, Low 3).
// The past only keeps recent facts out of the next draw, and a gone question is never drawn again, so it is no
// reason to turn down the round in play. A round left without a question goes.
func knownPast(past [][]string) [][]string {
	out := make([][]string, 0, len(past))
	for _, r := range past {
		var known []string
		for _, id := range r {
			if _, ok := bank.byID[id]; ok {
				known = append(known, id)
			}
		}
		if len(known) > 0 {
			out = append(out, known)
		}
	}
	return out
}

// valid checks a save from a file: each field in range, the questions in the bank, and the picks, the scores,
// the phase and the taps of Next and Again as the rules leave them.
func (g *state) valid() error {
	bad := kit.Errorf("bad save")
	if err := g.checkSettings(); err != nil {
		return err
	}
	if g.Phase == "meet" || g.Phase == "apart" {
		return g.validMeet()
	}
	if g.Phase != "ask" && g.Phase != "key" && g.Phase != "end" || g.Stamps != nil {
		return bad
	}
	// the questions: the bank's, of the level (else the bank is newer than the save), none twice
	if len(g.IDs) != g.total() {
		return bad
	}
	seen := map[string]bool{}
	for _, id := range g.IDs {
		q, ok := bank.byID[id]
		if !ok || !fits(g.Level, bank.all[q]) {
			return oldQuestions()
		}
		if seen[id] {
			return bad
		}
		seen[id] = true
	}
	if g.Past == nil || len(g.Past) > keepPast {
		return bad
	}
	// a past round asked each question once; two rounds may share one (the draw brings a recent question back
	// when its kind has too few left). A question the bank no longer has is no fault here: load drops it.
	for _, r := range g.Past {
		if len(r) == 0 || len(r) > 2*perPerson {
			return bad
		}
		in := map[string]bool{}
		for _, id := range r {
			if in[id] {
				return bad
			}
			in[id] = true
		}
	}
	// the picks: one pair per question shown; a seat that does not answer has none
	if g.Number < 1 || g.Number > len(g.IDs) || len(g.Picks) != g.Number {
		return bad
	}
	var score [2]int
	for i, p := range g.Picks {
		need, last := g.answers(i), i == g.cur()
		done := true
		for s := range 2 {
			switch {
			case !need[s]:
				if p[s] != notYet {
					return bad
				}
			case p[s] == notYet:
				if !last {
					return bad
				}
				done = false
			case p[s] == none:
				if g.Mode != "linked" {
					return bad
				}
			case p[s] < 0 || p[s] > 3:
				return bad
			}
		}
		if g.Mode == "tablet" && (p[0] == notYet) != (p[1] == notYet) {
			return bad // the tablet picks right after the person
		}
		if g.Mode == "tablet" && p[1] != notYet && p[1] != g.tabletPick(i) {
			return bad
		}
		if last && done != (g.Phase != "ask") {
			return bad
		}
		if !done {
			continue
		}
		for s := range 2 {
			if need[s] && p[s] == g.right(i) {
				score[s]++
			}
		}
	}
	if score != g.Score || (g.Phase == "end") != (g.Phase != "ask" && g.Number == len(g.IDs)) {
		return bad
	}
	// Next and Again: only on two tablets, under the key and at the end, and never both (that moves on)
	if g.Mode != "linked" || g.Phase != "key" {
		if g.Next != [2]bool{} {
			return bad
		}
	} else {
		p := g.Picks[g.cur()]
		if g.Next[0] && g.Next[1] || g.Next[0] && p[1] == none || g.Next[1] && p[0] == none {
			return bad
		}
	}
	if g.Again != [2]bool{} && (g.Mode != "linked" || g.Phase != "end" || g.Again[0] && g.Again[1]) {
		return bad
	}
	return nil
}

// validMeet checks a save of two tablets before their first round: no question yet, the stamps sent so far; in
// "meet" each this build's (else the room's bank is newer than the save), in "apart" one of another bank.
func (g *state) validMeet() error {
	bad := kit.Errorf("bad save")
	if g.Mode != "linked" || len(g.IDs) != 0 || g.Number != 0 || len(g.Picks) != 0 || g.Score != [2]int{} ||
		g.Next != [2]bool{} || g.Again != [2]bool{} || g.Past == nil || len(g.Past) != 0 || len(g.Stamps) != 2 {
		return bad
	}
	other := false
	for _, s := range g.Stamps {
		other = other || s != "" && s != bankStamp
	}
	switch {
	case g.Phase == "meet" && other:
		return oldQuestions()
	case g.Phase == "meet" && g.Stamps[0] == bankStamp && g.Stamps[1] == bankStamp:
		return bad // the round starts on the second stamp
	case g.Phase == "apart" && !other:
		return oldQuestions()
	}
	return nil
}

// CheckView checks a view that came from the game room against the bank: the question is the bank's in the
// view's language, the choices are an order of its four, the key stands where the bank's right answer stands,
// and each number is in range. The key and the other's pick show only after the question is answered.
func CheckView(raw json.RawMessage) error {
	bad := kit.Errorf("bad view")
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	mode := v.Mode
	if mode == "" {
		mode = "alone"
	}
	settings := state{Mode: mode, Lang: v.Lang, Level: v.Level, Vs: v.Vs}
	if v.Mode == "alone" || settings.checkSettings() != nil {
		return bad
	}
	// two tablets, a room of another bank (or of a build before the stamp): the page shows only errApart
	if mode == "linked" && v.Bank != bankStamp {
		return nil
	}
	if mode != "linked" && (v.Bank != "" || v.Stamped) {
		return bad
	}
	if v.Phase == "meet" || v.Phase == "apart" {
		if mode != "linked" || v.Vs != 0 || v.Seat < 0 || v.Seat > 1 || v.Number != 0 || v.Total != settings.total() ||
			v.Scores != [2]int{} || v.Question != (qview{}) || v.Mine != notYet || v.OtherDone || v.Right != nil ||
			v.Other != nil || v.Next || v.TheyNext || v.Again || v.TheyAgain || v.Result != "" ||
			v.Stamped && v.Phase != "meet" {
			return bad
		}
		return nil
	}
	if v.Stamped {
		return bad
	}
	if v.Total != settings.total() || v.Number < 1 || v.Number > v.Total || v.Seat < 0 || v.Seat > 1 ||
		v.Seat == 1 && mode != "linked" && mode != "two" {
		return bad
	}
	for _, s := range v.Scores {
		if s < 0 || s > perPerson || s > v.Number {
			return bad
		}
	}
	if v.Phase != "ask" && v.Phase != "key" && v.Phase != "end" || v.Phase == "end" && v.Number != v.Total {
		return bad
	}
	// the question
	n, ok := bank.byID[v.Question.ID]
	if !ok {
		return bad
	}
	q, l := bank.all[n], slices.Index(Langs, v.Lang)
	if !fits(v.Level, q) || v.Question.Prompt != Kinds[q.Kind].Prompt[l] ||
		v.Question.Subject != q.Text[l][0] {
		return bad
	}
	shown := slices.Clone(v.Question.Choices[:])
	bankFour := slices.Clone(q.Text[l][1:])
	slices.Sort(shown)
	slices.Sort(bankFour)
	if !slices.Equal(shown, bankFour) {
		return bad
	}
	// the picks and the key
	pickOK := func(p int) bool { return p >= -1 && p <= 3 }
	if !pickOK(v.Mine) || v.Phase == "ask" && v.Mine >= 0 && mode != "linked" {
		return bad
	}
	if (v.Phase == "ask") != (v.Right == nil) || (v.Right == nil) != (v.Other == nil) {
		return bad
	}
	if v.Right != nil {
		if *v.Right < 0 || *v.Right > 3 || v.Question.Choices[*v.Right] != q.Text[l][1] || !pickOK(*v.Other) ||
			*v.Other >= 0 && mode != "linked" && mode != "tablet" {
			return bad
		}
	}
	if v.OtherDone && mode != "linked" {
		return bad
	}
	// the taps and the result
	if (v.Next || v.TheyNext) && (mode != "linked" || v.Phase != "key") ||
		(v.Again || v.TheyAgain) && (mode != "linked" || v.Phase != "end") {
		return bad
	}
	want := ""
	if v.Phase == "end" && mode != "alone" {
		want = map[int]string{-1: "draw", 0: "win", 1: "loss"}[kit.Lead(v.Scores[v.Seat], v.Scores[1-v.Seat])]
	}
	if v.Result != want || v.Record != v.Lang+strconv.Itoa(v.Level) {
		return bad
	}
	return nil
}
