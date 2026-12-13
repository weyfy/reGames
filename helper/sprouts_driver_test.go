package main

import (
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"testing"
)

// The sprouts driver knows every act the page sends (its hostile values go through each of them), and where the
// hand finds no line it answers the call states as a player would: it calls a draw when it may, after "A line
// fits" it asks to see the line, and asked to show one it agrees to a draw. "again" is the room's act, not the
// game's.
func TestSproutsDriver(t *testing.T) {
	src, err := os.ReadFile("../games/sprouts/Page.qml")
	if err != nil {
		t.Fatal(err)
	}
	dr := drivers()["sprouts"]
	acts := regexp.MustCompile(`act\(\{ *([a-zA-Z]+):`).FindAllStringSubmatch(string(src), -1)
	if len(acts) < 6 {
		t.Fatalf("only %d acts found on the page", len(acts))
	}
	for _, m := range acts {
		if m[1] != "again" && !slices.Contains(dr.keys, m[1]) {
			t.Errorf("the page sends %q, the driver's keys lack it", m[1])
		}
	}
	for _, c := range []struct {
		v    view
		want string
	}{
		{view{"canCall": true}, `{"draw":true}`},
		{view{"fits": true}, `{"show":true}`},
		{view{"fits": true, "show": true}, `{"agree":true}`},
	} {
		if sproutsPlan(c.v) != nil {
			t.Fatalf("%v: the hand finds a line on an empty page", c.v)
		}
		for seed := range uint64(20) {
			if out := sproutsCands(c.v, rand.New(rand.NewPCG(seed, 1)), 0); !slices.Contains(out, c.want) {
				t.Errorf("%v, seed %d: no %s among %v", c.v, seed, c.want, out)
				break
			}
		}
	}
}
