package quiz

import (
	"errors"
	"math/rand/v2"

	"gamespaper/kit"
)

// drawTries bounds the draws of one round: a draw starts again when a kind would come twice in a row. Over the
// bank no round needs more than a few (TestDraw).
const drawTries = 200

// childElements: in a round for children one place in this many is an element question (two of ten, four of
// twenty); the other categories share the rest evenly.
const childElements = 5

// smallCategory: a category with fewer questions than this on a level gets half a share there, so its few
// questions do not come round again and again.
const smallCategory = 30

// smallKind: inside its category a kind with fewer questions than this on a level gets half a share, so the
// category's places do not bring its few questions again and again.
const smallKind = 12

// draw picks the n questions of a round from the seed: for each place first a category, each category as often
// as the others as far as n allows (the rest go to categories drawn at random; for children the elements have
// their fixed share, childElements; a category with fewer than smallCategory questions on the level has half a
// share), then a kind of that category that is not the kind before (one with fewer than smallKind questions on
// the level half as often as the others, pickKind), then a question of that kind whose fact is
// not yet in the round (factOf: the same element, capital, border, fraction value or planet never twice). A
// question whose fact is in recent (the facts of the last five rounds, recentFacts) is left out while its kind
// has another one left. It returns the questions (indexes into b.all) and the number of tries it took.
func draw(b *questions, level, n int, seed uint64, recent map[string]bool) ([]int, int, error) {
	qs, _, tries, err := drawBack(b, level, n, seed, recent)
	return qs, tries, err
}

// recentFacts is the facts of the past rounds' questions; the save keeps the ids, the facts come from the bank,
// and an id the bank no longer has is skipped.
func recentFacts(b *questions, past [][]string) map[string]bool {
	recent := map[string]bool{}
	for _, r := range past {
		for _, id := range r {
			if q, ok := b.byID[id]; ok {
				recent[b.all[q].Fact] = true
			}
		}
	}
	return recent
}

// drawBack is draw that also says at which places of the round the fall-back brought a recent fact back (its
// kind had no other question left).
func drawBack(b *questions, level, n int, seed uint64, recent map[string]bool) ([]int, []int, int, error) {
	pool := b.pool(level)
	var cats []string
	kinds := map[string][]int{}
	for _, c := range Categories {
		for k, kind := range Kinds {
			if kind.Category == c && len(pool[k]) > 0 {
				kinds[c] = append(kinds[c], k)
			}
		}
		if len(kinds[c]) > 0 {
			cats = append(cats, c)
		}
	}
	if len(cats) == 0 {
		return nil, nil, 0, errors.New("no questions for this level")
	}
	fixed := map[string]int{}
	if level == 1 && len(kinds[CatElements]) > 0 && len(cats) > 1 {
		fixed[CatElements] = n / childElements
	}
	// the others share the rest; a small one has half a share
	var rest []string
	small := map[string]bool{}
	for _, c := range cats {
		if _, ok := fixed[c]; ok {
			continue
		}
		size := 0
		for _, k := range kinds[c] {
			size += len(pool[k])
		}
		rest = append(rest, c)
		small[c] = size < smallCategory
	}
	r := kit.Rand(seed, 0x9e3779b97f4a7c15)
	for try := 1; try <= drawTries; try++ {
		if out, back := drawOnce(b, pool, kinds, fixed, rest, small, n, r, recent); out != nil {
			return out, back, try, nil
		}
	}
	return nil, nil, drawTries, errors.New("no round without a kind twice in a row")
}

// categorySlots gives the category of each place of a round (in no order yet): the fixed shares, then passes over
// the rest, each pass a place for every category of the rest, for a small one only every second pass; the places
// left over go to categories of the next pass drawn without repeat.
func categorySlots(fixed map[string]int, rest []string, small map[string]bool, n int, r *rand.Rand) []string {
	slots := make([]string, 0, n)
	for _, c := range Categories {
		for range fixed[c] {
			slots = append(slots, c)
		}
	}
	for p := 0; len(rest) > 0 && len(slots) < n; p++ {
		var pass []string
		for _, c := range rest {
			if p%2 == 0 || !small[c] {
				pass = append(pass, c)
			}
		}
		if len(slots)+len(pass) <= n {
			slots = append(slots, pass...)
			continue
		}
		for _, i := range r.Perm(len(pass))[:n-len(slots)] {
			slots = append(slots, pass[i])
		}
	}
	return slots
}

func drawOnce(b *questions, pool [][]int, kinds map[string][]int, fixed map[string]int, rest []string,
	small map[string]bool, n int, r *rand.Rand, recent map[string]bool) ([]int, []int) {
	slots := categorySlots(fixed, rest, small, n, r)
	r.Shuffle(len(slots), func(i, j int) { slots[i], slots[j] = slots[j], slots[i] })
	used := map[string]bool{} // the facts of the round so far
	out := make([]int, 0, n)
	var back []int // the places where the fall-back was used
	prev := -1
	for _, c := range slots {
		var ks []int
		for _, k := range kinds[c] {
			if k != prev && free(b, pool[k], used, nil) > 0 {
				ks = append(ks, k)
			}
		}
		if len(ks) == 0 {
			return nil, nil
		}
		k := pickKind(ks, pool, r)
		skip := recent
		if free(b, pool[k], used, recent) == 0 {
			skip = nil // too few left: the last rounds' facts come back
			back = append(back, len(out))
		}
		left := free(b, pool[k], used, skip)
		pick := r.IntN(left)
		for _, q := range pool[k] {
			if used[b.all[q].Fact] || skip[b.all[q].Fact] {
				continue
			}
			if pick == 0 {
				used[b.all[q].Fact] = true
				out = append(out, q)
				break
			}
			pick--
		}
		prev = k
	}
	return out, back
}

// pickKind draws one of the kinds ks: one with fewer than smallKind questions in its pool has half the chance of
// the others. Without a small kind among ks the draw is the plain one, so such rounds stay as they were.
func pickKind(ks []int, pool [][]int, r *rand.Rand) int {
	total, small := 0, false
	for _, k := range ks {
		if len(pool[k]) < smallKind {
			total++
			small = true
		} else {
			total += 2
		}
	}
	if !small {
		return ks[r.IntN(len(ks))]
	}
	pick := r.IntN(total)
	for _, k := range ks {
		w := 2
		if len(pool[k]) < smallKind {
			w = 1
		}
		if pick < w {
			return k
		}
		pick -= w
	}
	return ks[len(ks)-1]
}

// free counts the questions of qs whose fact is neither used nor in skip.
func free(b *questions, qs []int, used map[string]bool, skip map[string]bool) int {
	n := 0
	for _, q := range qs {
		if !used[b.all[q].Fact] && !skip[b.all[q].Fact] {
			n++
		}
	}
	return n
}
