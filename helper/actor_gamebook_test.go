//go:build !race

package main

import (
	"strings"
	"testing"
	"time"
)

// The gamebook ends in the solo plan: a reading at random reaches an ending, and the report names the ending.
// A gamebook has no winner and no score, so without its own line in endText the step counted as failed.
func TestActorGamebookEnds(t *testing.T) {
	fastTables(t)
	r := newActorRun(t, "solo", t.TempDir(), "gamebook")
	r.o.seed, r.o.realPace, r.o.maxDur = 1, false, 2*time.Minute
	r.run()
	steps, _ := r.lines(t)
	games := 0
	for _, s := range steps {
		if s.Step != "game" {
			continue
		}
		games++
		if !s.OK || !strings.Contains(s.Detail, "over after") || !strings.Contains(s.Detail, "; ending ") {
			t.Errorf("the reading did not end with a named ending: %v %s", s.OK, s.Detail)
		}
	}
	if games == 0 {
		t.Error("the solo plan played no game")
	}
}
