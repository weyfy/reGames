package hallstogether

import (
	"fmt"
	"testing"
)

// The cost of the waiting tablet's screen (brief: a redraw count per partner step, as the game alone's
// screencost_test.go). A map square draws again only when its look string changes (Tile.qml through the solo
// tile): in Light its code; in Dark also the grounds of its four neighbours (Page.around) and its light step
// (Page.stepAt, three tones). Over the careful pair's runs on two tablets, each action of one seat is a partner
// step for the other seat's tablet: count the squares whose look changes in that tablet's view. An action may be a
// walk of many ticks (a tap far away), so a step here is larger than the game alone's one square.

func tileLook(v view, i int, dark bool) string {
	c := v.Cells[i]
	if !dark {
		return c
	}
	x, y := i%v.W, i/v.W
	at := func(cx, cy int) byte {
		if cx < 0 || cy < 0 || cx >= v.W || cy >= v.H {
			return ' '
		}
		return v.Cells[cy*v.W+cx][0]
	}
	return fmt.Sprintf("%s [%c%c%c%c] %c", c, at(x, y-1), at(x+1, y), at(x, y+1), at(x-1, y), v.Lit[i])
}

func changed(a, b view, dark bool) int {
	n := 0
	for i := range b.Cells {
		if tileLook(a, i, dark) != tileLook(b, i, dark) {
			n++
		}
	}
	return n
}

type stepCost struct {
	steps, sum, most, stairs int
}

func (c *stepCost) add(n int, stair bool) {
	if stair {
		c.stairs++ // a new map: the page asks for one full refresh (Page.qml), as in the game alone
		return
	}
	c.steps++
	c.sum += n
	c.most = max(c.most, n)
}

func (c stepCost) avg() float64 { return float64(c.sum) / float64(max(c.steps, 1)) }

func TestScreenCostPartnerStep(t *testing.T) {
	var waitL, waitD, ownL, ownD stepCost
	for _, seed := range []int{7, 11, 19} {
		g := fresh("linked", seed, 0, []string{"soldier"}, []Run{})
		mustAct(t, g, 1, `{"hero":"scout"}`)
		b := &pairBot{careful: true}
		for k := 0; k < 3*maxTicks && g.Over == ""; k++ {
			s, a := b.next(g)
			before := [2]view{viewOf(g, 0), viewOf(g, 1)}
			if act(g, s, a) != nil {
				mustAct(t, g, s, goAct(g.Heroes[s].at()))
			}
			if g.Over != "" {
				break
			}
			after := [2]view{viewOf(g, 0), viewOf(g, 1)}
			w, stair := 1-s, before[0].Depth != after[0].Depth
			waitL.add(changed(before[w], after[w], false), stair)
			waitD.add(changed(before[w], after[w], true), stair)
			ownL.add(changed(before[s], after[s], false), stair)
			ownD.add(changed(before[s], after[s], true), stair)
		}
	}
	for _, r := range []struct {
		name string
		c    stepCost
	}{{"waiting tablet, Light", waitL}, {"waiting tablet, Dark", waitD}, {"acting tablet, Light", ownL}, {"acting tablet, Dark", ownD}} {
		t.Logf("%-22s %d steps: average %.1f squares a step, largest %d; %d full refreshes on a stair", r.name, r.c.steps, r.c.avg(), r.c.most, r.c.stairs)
	}
	if waitL.steps < 1000 {
		t.Fatalf("only %d partner steps", waitL.steps)
	}
	// The sight is shared, so the waiting tablet draws what the acting tablet draws, but for the two hero marks.
	if waitL.avg() > ownL.avg()+0.5 || waitD.avg() > ownD.avg()+0.5 {
		t.Errorf("the waiting tablet draws more than the acting one: Light %.1f against %.1f, Dark %.1f against %.1f",
			waitL.avg(), ownL.avg(), waitD.avg(), ownD.avg())
	}
}
