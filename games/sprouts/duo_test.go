package sprouts

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/duo/duotest"
	"gamespaper/room"
)

// linkedPick: from a seat's view, the next action of a line that the judge takes (Hand, sent in pieces as the
// page sends them, then the lift), then the new dot on a spot that rnd picks. With no such line, a call for a
// draw where the game offers it, else the lift alone. A call is answered "A line fits" one time in three; then
// the caller with no such line asks to see one, and the other side, with no such line either, agrees.
func linkedPick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var w view
	b, _ := json.Marshal(v)
	if err := json.Unmarshal(b, &w); err != nil {
		return `{"lift":true}`
	}
	if len(w.Pend) > 0 {
		k := w.Spots[rnd.IntN(len(w.Spots))]
		return fmt.Sprintf(`{"done":[%d,%d]}`, w.Pend[2*k], w.Pend[2*k+1])
	}
	if w.Called {
		if rnd.IntN(3) == 0 {
			return `{"fits":true}`
		}
		return `{"agree":true}`
	}
	// The same seeds for each piece of one line, so the pieces join; a few seeds, as a hand that tries again.
	var raw []int
	for seed := uint64(0); raw == nil && seed < 8; seed++ {
		raw = Hand(w.Dots, w.Pts, w.Lines, seed)
	}
	if i := 2 * MaxPiece * w.Drawn; i < len(raw) {
		p, _ := json.Marshal(map[string]any{"pen": raw[i:min(len(raw), i+2*MaxPiece)], "start": w.Drawn == 0})
		return string(p)
	}
	switch {
	case raw == nil && w.Show:
		return `{"agree":true}`
	case raw == nil && w.Fits:
		return `{"show":true}`
	case raw == nil && w.CanCall:
		return `{"draw":true}`
	}
	return `{"lift":true}`
}

// startLine: the first line of a game of 3 dots, dot 0 to dot 1 by hand, as the page sends it.
func startLine() []string {
	p := start(3)
	acts := pieces(hand(line{P: []pt{p.dots[0], p.dots[1]}}))
	return append(acts, `{"lift":true}`)
}

// TestLinked plays linked games to the end, as the room does; the tablet checks each view of each seat. The
// dots pass through; a level and other keys do not. Each piece is within duo.MaxAct.
func TestLinked(t *testing.T) {
	for _, dots := range []int{2, 3, 5} {
		m := duotest.New(t, Def(), fmt.Sprintf(`{"mode":"linked","dots":%d}`, dots))
		if dots == 3 {
			acts := startLine()
			m.Play(acts[0])
			m.Hostile()
			m.Reload()
			m.Play(acts[1:]...)
			v, _ := m.View(0)
			var w view
			_ = json.Unmarshal(v, &w)
			if len(w.Pend) == 0 {
				t.Fatalf("the first line waits for no dot: %s", v)
			}
			m.Hostile()
			m.Reload()
		}
		n := m.Auto(linkedPick, 1, 3000)
		_, p := m.View(0)
		t.Logf("%d dots: %d more actions, seat 0 %s", dots, n, p.Result)
		m.Again()
		m.Auto(linkedPick, 3, 3000)
		m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","dots":6}`, `{"mode":"linked","dots":1}`,
			`{"mode":"linked","dots":3,"x":1}`, `{"mode":"linked","human":2}`)
	}
	// The largest piece the page sends fits one action of the room.
	big := make([]int, 2*MaxPiece)
	for i := range big {
		big[i] = Grid
	}
	if b, _ := json.Marshal(map[string][]int{"pen": big}); len(b) > duo.MaxAct {
		t.Fatalf("a piece of %d points is %d bytes, over duo.MaxAct", MaxPiece, len(b))
	}
}

// Hostile seats: the other seat's line, a piece out of turn, a huge line, points outside the paper, a thousand
// pieces, a new dot off the line, Done without a line, and actions Sprouts does not have on two tablets are
// refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","dots":3}`)
	a := m.Mover()
	b := 1 - a
	refuse := func(what string, cases [][2]string) {
		t.Helper()
		before, _ := m.G.(kit.Game).Save()
		seats := map[string]int{"a": a, "b": b, "2": 2, "-1": -1}
		for _, c := range cases {
			if err := m.G.ActFor(seats[c[0]], json.RawMessage(c[1])); err == nil {
				t.Errorf("%s: seat %s: %.60s was taken", what, c[0], c[1])
			}
			m.Check()
		}
		after, _ := m.G.(kit.Game).Save()
		if string(before) != string(after) {
			t.Fatalf("%s: a refused action changed the match", what)
		}
	}
	huge := `{"pen":[` + strings.TrimSuffix(strings.Repeat("500,500,", 5000), ",") + `]}`
	refuse("a at turn, nothing drawn", [][2]string{
		{"b", `{"pen":[330,500,340,500]}`}, // the other seat
		{"b", `{"lift":true}`},
		{"b", `{"done":[500,500]}`},
		{"a", `{"done":[500,500]}`}, // Done without a line
		{"a", `{"lift":true}`},      // a lift without a line
		{"a", huge},                 // a huge line in one piece
		{"a", `{"pen":[-1,500]}`},   // outside the paper
		{"a", `{"pen":[500,1001]}`},
		{"a", `{"pen":[500]}`},
		{"a", `{"pen":"500,500"}`},
		{"a", `{"pen":[500.5,500]}`},
		{"a", `{"pen":[]}`},
		{"a", `{"pen":[500,500],"lift":true}`},
		{"a", `{"undo":true}`},
		{"a", `{"hint":true}`},
		{"a", `{"again":true}`},
		{"a", `{"level":3}`},
		{"2", `{"pen":[330,500]}`},
		{"-1", `{"pen":[330,500]}`},
	})
	// A thousand pieces: the game takes MaxPieces of them, then refuses; the lift refuses the line.
	taken := 0
	for range 1000 {
		if m.G.ActFor(a, json.RawMessage(`{"pen":[500,500]}`)) == nil {
			taken++
		}
	}
	m.Check()
	if taken != MaxPieces {
		t.Fatalf("%d pieces taken, want %d", taken, MaxPieces)
	}
	refuse("a drawing", [][2]string{
		{"b", `{"pen":[500,500]}`},
		{"b", `{"lift":true}`},
		{"a", `{"done":[500,500]}`},
	})
	if err := m.G.ActFor(a, json.RawMessage(`{"lift":true}`)); err != nil {
		t.Fatal(err)
	}
	if v, _ := m.View(a); !strings.Contains(string(v), `"note":"`+rStart+`"`) || m.Mover() != a {
		t.Fatalf("the line of a thousand pieces stays: %s", v)
	}
	// A judged line waits for its dot: the dot off the line, the other seat's dot and a new line are refused.
	acts := startLine()
	for _, x := range acts {
		if err := m.G.ActFor(a, json.RawMessage(x)); err != nil {
			t.Fatal(err)
		}
	}
	m.Check()
	refuse("a line waits for its dot", [][2]string{
		{"a", `{"done":[500,900]}`}, // off the line
		{"a", `{"done":[500,280]}`}, // on its end: a dot already
		{"a", `{"done":[500,500,510,500]}`},
		{"a", `{"pen":[330,500]}`},
		{"a", `{"lift":true}`},
		{"b", `{"done":[500,500]}`},
	})
	var w view
	v, _ := m.View(a)
	_ = json.Unmarshal(v, &w)
	k := w.Spots[0]
	if err := m.G.ActFor(a, json.RawMessage(fmt.Sprintf(`{"done":[%d,%d]}`, w.Pend[2*k], w.Pend[2*k+1]))); err != nil {
		t.Fatal(err)
	}
	m.Check()
	if m.Mover() != b {
		t.Fatal("the turn did not pass")
	}
	refuse("b at turn", [][2]string{{"a", `{"pen":[330,500]}`}, {"a", `{"done":[500,500]}`}})
}

// Secrecy: Sprouts hides nothing; both seats see the same drawing.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","dots":3}`)
	m.Play(startLine()...)
	x, _ := m.View(0)
	y, _ := m.View(1)
	var vx, vy map[string]json.RawMessage
	_ = json.Unmarshal(x, &vx)
	_ = json.Unmarshal(y, &vy)
	for k := range vx {
		if k != "duo" && string(vx[k]) != string(vy[k]) {
			t.Errorf("the seats see %s differently", k)
		}
	}
}

// roomNew asks a room for a new linked table of Sprouts.
func roomNew(t *testing.T, defs []kit.Def) (int, string) {
	t.Helper()
	r := room.New(room.Config{Games: defs, Rules: map[string]string{"sprouts": Rules}})
	defer r.Close()
	hq := httptest.NewRequest(http.MethodPost, "http://room/api/new", strings.NewReader(`{"game":"sprouts","opts":{"mode":"linked","dots":3}}`))
	hq.RemoteAddr, hq.Host = "[fd00::20]:40000", "[fd00::5]:8116"
	hq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, hq)
	body, _ := io.ReadAll(w.Result().Body)
	return w.Code, string(body)
}

// A room with the game makes the table; an older room without it says so in the words the tablet shows.
func TestRoomTable(t *testing.T) {
	if code, body := roomNew(t, []kit.Def{Def()}); code != http.StatusOK {
		t.Fatalf("a room with the game: %d %s", code, body)
	}
	other := kit.Def{ID: "other", Title: "Other", New: newGame, Load: load}
	code, body := roomNew(t, []kit.Def{other})
	if code != http.StatusNotFound || !strings.Contains(body, "This room does not have that game.") {
		t.Fatalf("an older room: %d %s", code, body)
	}
}
