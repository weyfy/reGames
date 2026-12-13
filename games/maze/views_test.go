package maze

import (
	"encoding/json"
	"slices"
	"testing"

	"gamespaper/games/numsquare"
)

// wayTo: a shortest way from the start to cell x, the start first.
func wayTo(m *Maze, x int) []int {
	d := m.distances(x)
	way := []int{m.Start}
	for cur := m.Start; cur != x; {
		for _, s := range sides {
			if j, ok := m.next(cur, s); ok && m.Open[cur]&s != 0 && d[j] == d[cur]-1 {
				cur = j
				break
			}
		}
		way = append(way, cur)
	}
	return way
}

// drawWay draws the way cells (the start first) in pieces of 32 steps.
func drawWay(t *testing.T, g *state, way []int) {
	t.Helper()
	for k := 0; k+1 < len(way); k += 32 {
		mustAct(t, g, lineAct(way[k:min(len(way), k+33)]...))
	}
}

// deadEndOff: the farthest dead end from the start whose way does not pass the goal.
func deadEndOff(m *Maze) int {
	d := m.distances(m.Start)
	best := -1
	for i, o := range m.Open {
		if ones(o) == 1 && i != m.Start && i != m.Goal && !slices.Contains(wayTo(m, i), m.Goal) && (best < 0 || d[i] > d[best]) {
			best = i
		}
	}
	return best
}

// TestQmlViews writes tools/qmltest/views_maze.js (NUMSQUARE_WRITE_VIEWS=1), the views the page test draws, and
// fails when the file is not the views of this build. The scenes, for each level: "fresh-<level>", "play-<level>"
// (half of a shortest way, then Show me: the next cells marked), "dead-<level>" (a way into the farthest dead
// end, then Show me: the cell to go back to), "end-<level>" (solved; on Strong round a loop when there is one).
func TestQmlViews(t *testing.T) {
	view := func(g *state) string {
		b, err := json.Marshal(g.View())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var scenes [][2]string
	for i, lv := range allLevels {
		seed := uint64(10 + i)
		g := newOf(t, `{"level":"`+lv+`"}`, seed)
		scenes = append(scenes, [2]string{"fresh-" + lv, view(g)})
		path := g.shortest(g.m.Start, nil)
		drawWay(t, g, path[:len(path)/2])
		mustAct(t, g, `{"hint":true}`)
		scenes = append(scenes, [2]string{"play-" + lv, view(g)})

		g = newOf(t, `{"level":"`+lv+`"}`, seed)
		x := deadEndOff(g.m)
		drawWay(t, g, wayTo(g.m, x))
		mustAct(t, g, `{"hint":true}`)
		if v := viewOf(g); v.Back < 0 {
			t.Fatalf("%s: the dead end scene marks no cell to go back to: %q", lv, v.Say)
		}
		scenes = append(scenes, [2]string{"dead-" + lv, view(g)})

		g = newOf(t, `{"level":"`+lv+`"}`, seed)
		way := path
		for k := 1; lv == "hard" && k+1 < len(path); k++ {
			avoid := make([]bool, len(g.m.Open))
			avoid[path[k]] = true
			if g.m.distancesAvoiding(g.m.Start, avoid)[g.m.Goal] > len(path)-1 {
				way = wayAvoiding(g.m, path[k])
				break
			}
		}
		drawWay(t, g, way)
		v := viewOf(g)
		if !v.Solved || lv == "hard" && v.Over == 0 {
			t.Fatalf("%s: the end scene: %+v", lv, v)
		}
		scenes = append(scenes, [2]string{"end-" + lv, view(g)})
		t.Logf("%s: shortest %d steps; end way %d steps", lv, len(path)-1, len(way)-1)
	}
	if err := numsquare.CheckViews("maze", scenes); err != nil {
		t.Fatal(err)
	}
}
