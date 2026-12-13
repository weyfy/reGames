package deephalls

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"
)

// The screen's cost of the Dark look (G11 point 4). A map square is drawn again only when its look string changes
// (Tile.qml): in Light that is its code; in Dark also the grounds of its four neighbours (Page.around) and, with
// distance tones, its light step (Page.stepAt). Over a recorded walk of 200 steps that goes down at least one
// stair, count per step the squares whose look changes in each look.

// tileLook is the part of Tile.qml's look string that changes on the map in one look: tones -1 is Light,
// 0 Dark without distance tones, 2 or 3 Dark with that many tones.
func tileLook(v view, i, tones int) string {
	c := v.Cells[i]
	if tones < 0 {
		return c
	}
	x, y := i%v.W, i/v.W
	at := func(cx, cy int) byte {
		if cx < 0 || cy < 0 || cx >= v.W || cy >= v.H {
			return ' '
		}
		return v.Cells[cy*v.W+cx][0]
	}
	step := int(v.Lit[i] - '0')
	if tones == 0 {
		step = 0
	} else if tones == 2 && step > 2 {
		step = 2
	}
	return fmt.Sprintf("%s [%c%c%c%c] %d", c, at(x, y-1), at(x+1, y), at(x, y+1), at(x-1, y), step)
}

type walkCost struct {
	avg   float64
	most  int
	level int // the most on a step down a stair
}

// recordWalk walks the beginner (one square per step) from a fresh level and returns the view after each step,
// the first view included.
func recordWalk(t *testing.T, seed int, hero string, n int) []view {
	t.Helper()
	g := fresh(seed, 0, hero, []Run{})
	b := &beginner{}
	out := []view{g.View().(view)}
	for k := 0; k < n && g.Over == ""; k++ {
		if err := act(g, stepper(b, g)); err != nil {
			if err := act(g, goAct(g.me())); err != nil {
				t.Fatal(err)
			}
		}
		out = append(out, g.View().(view))
	}
	return out
}

func costOf(walk []view, tones int) walkCost {
	var c walkCost
	sum := 0
	for s := 1; s < len(walk); s++ {
		a, b, n := walk[s-1], walk[s], 0
		for i := range b.Cells {
			if tileLook(a, i, tones) != tileLook(b, i, tones) {
				n++
			}
		}
		sum += n
		c.most = max(c.most, n)
		if a.Depth != b.Depth {
			c.level = max(c.level, n)
		}
	}
	c.avg = float64(sum) / float64(len(walk)-1)
	return c
}

// The rule of point 4: if Dark with distance tones costs more than three times Light on average, the page
// shows two tones (next to the hero, the rest of the sight). Page.qml's tones holds what this walk decided.
func TestScreenCost(t *testing.T) {
	const steps = 200
	walk := recordWalk(t, 7, "soldier", steps)
	if len(walk) != steps+1 {
		t.Fatalf("the walk ended after %d steps", len(walk)-1)
	}
	levels := 0
	for s := 1; s < len(walk); s++ {
		if walk[s].Depth != walk[s-1].Depth {
			levels++
		}
	}
	if levels == 0 {
		t.Fatal("the walk went down no stair")
	}
	light, dark0, dark3, dark2 := costOf(walk, -1), costOf(walk, 0), costOf(walk, 3), costOf(walk, 2)
	t.Logf("a walk of %d steps, %d of them down a stair, on a map of %d squares", steps, levels, len(walk[0].Cells))
	for _, r := range []struct {
		name string
		c    walkCost
	}{{"Light", light}, {"Dark without distance tones", dark0}, {"Dark with 3 tones", dark3}, {"Dark with 2 tones", dark2}} {
		t.Logf("%-28s average %.1f squares a step, largest step %d, largest step down a stair %d", r.name, r.c.avg, r.c.most, r.c.level)
	}
	m := regexp.MustCompile(`property int tones: (\d)`).FindSubmatch(must(os.ReadFile("Page.qml")))
	if m == nil {
		t.Fatal("Page.qml has no tones")
	}
	pageTones, _ := strconv.Atoi(string(m[1]))
	want := 3
	if dark3.avg > 3*light.avg {
		want = 2
	}
	if pageTones != want {
		t.Errorf("Dark with 3 tones averages %.1f squares a step, Light %.1f (%.1f times): the page should show %d tones, Page.qml shows %d",
			dark3.avg, light.avg, dark3.avg/light.avg, want, pageTones)
	}
	if dark0.avg < light.avg || dark3.avg < dark0.avg || dark2.avg > dark3.avg {
		t.Errorf("the looks' costs are out of order: %v %v %v %v", light, dark0, dark2, dark3)
	}
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
