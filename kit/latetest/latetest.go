// Package latetest bounds how late a think with a time limit ends, by a reference measured in the same run.
//
// A bound by the wall clock with a fixed margin is too tight on a busy machine or too wide to see a slow think.
// Here the reference is a plain loop that runs a step of work, reads the clock, and goes on until a deadline of
// its own, right before and right after the think, under the same load. How late that loop ends is what the
// machine costs right now. A think may end past its limit by a small fixed part (Slack) and 3 times that: a
// think that ends seconds late fails on a busy machine as on an idle one, and a think that stops in time passes on
// both.
package latetest

import (
	"testing"
	"time"
)

const (
	// Slack: the fixed part a think may end past its limit. It covers the step the think is in when its time
	// ends, and one pause of a starved machine that hits the think and not the reference.
	Slack = 250 * time.Millisecond
	// Times: the think may also end this many times as late as the reference.
	Times = 3
	// window: how long the reference loop runs; how late it ends does not depend on it.
	window = 200 * time.Millisecond
	// guard: a think that has not ended this long past its limit hangs.
	guard = 2 * time.Minute
)

// Spin is a step of a few microseconds of plain work, for a think that reads the clock that often.
func Spin() {
	x := uint64(1)
	for range 2000 {
		x = x*6364136223846793005 + 1442695040888963407
	}
	sink = x
}

var sink uint64

// Ref runs step and reads the clock, again and again, until window after its start. It says how late past that
// deadline it ended.
func Ref(step func()) time.Duration {
	end := time.Now().Add(window)
	for time.Now().Before(end) {
		step()
	}
	return time.Since(end)
}

// Bound: how late past its limit a think may end, by the reference ref.
func Bound(ref time.Duration) time.Duration { return Slack + Times*ref }

// Check runs think, which must end within limit of its start, between two references with step (step: the work
// the think does between two reads of the clock). It fails t when the think ends later than Bound past its
// limit in each of two tries: a second try takes one hitch of the machine out, a slow think fails both. It logs
// each try and returns the time of the last one. think runs in a goroutine of its own, so it must not call
// t.Fatal.
func Check(t testing.TB, name string, limit time.Duration, step, think func()) time.Duration {
	t.Helper()
	var took time.Duration
	for try := 1; try <= 2; try++ {
		before := Ref(step)
		took = Run(t, name, limit, think)
		ref := max(before, Ref(step))
		late := took - limit
		t.Logf("%s: %v, limit %v, %v late; the reference loop %v late, so at most %v (try %d)", name,
			took.Round(time.Millisecond), limit, late.Round(time.Millisecond), ref.Round(100*time.Microsecond),
			Bound(ref).Round(time.Millisecond), try)
		if late <= Bound(ref) {
			return took
		}
	}
	t.Errorf("%s: ended more than %v and %d times the reference past its limit %v, in both tries", name, Slack, Times, limit)
	return took
}

// Run runs think and says how long it took. A think that has not ended 2 minutes past limit fails t at once: it
// hangs.
func Run(t testing.TB, name string, limit time.Duration, think func()) time.Duration {
	t.Helper()
	start := time.Now()
	done := make(chan struct{})
	go func() {
		defer close(done)
		think()
	}()
	select {
	case <-done:
		return time.Since(start)
	case <-time.After(limit + guard):
		t.Fatalf("%s: not ended %v past its limit %v", name, guard, limit)
		return 0
	}
}
