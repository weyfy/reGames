package main

import (
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

// Deep halls together under the actor (pack G26): on one tablet every variant of the driver (easy, normal, hard,
// a pair that follows) is played to its end card. Nothing is written to the data folder.
func TestActorHallsTogetherOneTablet(t *testing.T) {
	fastTables(t)
	data := actorData(t, "", "Desk")
	before := folderPrint(t, data)
	r := newActorRun(t, "solo", data, "hallstogether")
	r.o.realPace = false
	r.run()
	games := 0
	for _, s := range r.passed(t, "hallstogether:game") {
		t.Logf("one tablet: %s %s", s.Step, s.Detail)
		if s.Step == "game" {
			games++
			if !strings.Contains(s.Detail, "over after") {
				t.Errorf("no end card: %s", s.Detail)
			}
		}
	}
	if games != len(drivers()["hallstogether"].opts) {
		t.Errorf("%d games on one tablet, want one per variant (%d)", games, len(drivers()["hallstogether"].opts))
	}
	if folderPrint(t, data) != before {
		t.Error("the data folder changed")
	}
	tempLeft(t, r.o.tmp)
}

// With a table code two actors play one run of two to its end, both reading the end. The room paces the waiting
// tablet's views (link/), so some 500 moves take minutes: behind GAMES_HALLS_FULL=1 with the other long runs.
func TestActorHallsTogetherCode(t *testing.T) {
	if os.Getenv("GAMES_HALLS_FULL") == "" {
		t.Skip("set GAMES_HALLS_FULL=1")
	}
	fastTables(t)
	rm := startActorRoom(t, "hallstogether")
	dh, dg := actorData(t, rm.addr, "Desk"), actorData(t, rm.addr, "Pad")
	bh, bg := folderPrint(t, dh), folderPrint(t, dg)
	h, g := newActorRun(t, "code", dh, "hallstogether"), newActorRun(t, "code", dg, "hallstogether")
	g.o.code = "-"
	pr, pw := io.Pipe()
	var codes syncBuf
	h.o.stderr = io.MultiWriter(pw, &codes)
	g.o.stdin = pr
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run(); pw.Close() }()
	wg.Wait()
	for _, s := range append(h.passed(t, "hallstogether:table", "hallstogether:end"), g.passed(t, "hallstogether:joined", "hallstogether:end")...) {
		t.Logf("two tablets: %s %s", s.Step, s.Detail)
	}
	rm.clean(t)
	if folderPrint(t, dh) != bh || folderPrint(t, dg) != bg {
		t.Error("a data folder changed")
	}
	tempLeft(t, h.o.tmp, g.o.tmp)
}
