package ghost

import (
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
	"gamespaper/room"
)

// pick: from the view, a letter toward a word (now and then any letter, a doubt or giving up); doubted, a word.
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var lang, row string
	var doubt bool
	_ = json.Unmarshal(v["lang"], &lang)
	_ = json.Unmarshal(v["row"], &row)
	_ = json.Unmarshal(v["doubt"], &doubt)
	g := &state{Lang: lang, Row: row, Doubt: doubt}
	return person(g, rnd)
}

// TestLinked plays linked games to the end, as the room does; the tablet checks each view of each seat. The
// language passes through; a level does not.
func TestLinked(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		m := duotest.New(t, Def(), `{"mode":"linked","lang":"`+lang+`"}`)
		m.Play(`{"letter":"t"}`)
		m.Hostile()
		m.Reload()
		n := m.Auto(pick, 1, 3000)
		_, p := m.View(0)
		t.Logf("%s: %d more actions, seat 0 %s", lang, n, p.Result)
		m.Again()
		m.Auto(pick, 3, 3000)
		m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","lang":"fr"}`, `{"mode":"linked","lang":"en","x":1}`)
	}
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a letter that is no letter, a letter for the other
// seat, a doubt out of turn, an answer to a doubt from the wrong seat, and actions Ghost does not have are
// refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","lang":"en"}`)
	a := m.Mover()
	m.Play(`{"letter":"t"}`)
	b := m.Mover()
	if a == b {
		t.Fatal("the turn did not pass")
	}
	refuse := func(cases [][2]string, seats map[string]int) {
		t.Helper()
		before, _ := m.G.(kit.Game).Save()
		for _, c := range cases {
			seat := seats[c[0]]
			if err := m.G.ActFor(seat, json.RawMessage(c[1])); err == nil {
				t.Errorf("seat %s: %.60s was taken", c[0], c[1])
			}
			m.Check()
		}
		after, _ := m.G.(kit.Game).Save()
		if string(before) != string(after) {
			t.Fatal("a refused action changed the match")
		}
	}
	seats := map[string]int{"a": a, "b": b, "2": 2, "-1": -1}
	// b is at turn on the row T.
	refuse([][2]string{
		{"a", `{"letter":"a"}`},   // a letter for the other seat
		{"a", `{"doubt":true}`},   // a doubt out of turn
		{"a", `{"none":true}`},    // giving up for the other seat
		{"b", `{"word":"tab"}`},   // a word without a doubt
		{"b", `{"letter":5}`},     // wrong type
		{"b", `{"letter":["a"]}`}, // wrong type
		{"b", `{"doubt":"yes"}`},  // wrong type
		{"b", `{"letter":"4"}`},   // a letter that is no letter
		{"b", `{"letter":"\u0000"}`},
		{"b", `{"letter":"ŝ"}`}, // a letter of another language
		{"b", `{"letter":"ab"}`},
		{"b", `{"letter":"` + strings.Repeat("x", 100000) + `"}`},
		{"b", `{"say":"` + strings.Repeat("x", 100000) + `"}`},
		{"b", `{"undo":true}`},
		{"b", `{"hint":true}`},
		{"b", `{"again":true}`},
		{"2", `{"letter":"a"}`},
		{"-1", `{"letter":"a"}`},
	}, seats)
	m.Play(`{"doubt":true}`)
	if m.Mover() != a {
		t.Fatal("the doubted seat does not answer")
	}
	// a was doubted on the row T and must show a word.
	refuse([][2]string{
		{"b", `{"word":"table"}`}, // an answer to a doubt from the wrong seat
		{"b", `{"none":true}`},
		{"b", `{"doubt":true}`},
		{"a", `{"letter":"a"}`},
		{"a", `{"doubt":true}`},
		{"a", `{"word":"cable"}`},
		{"a", `{"word":"tab"}`},
		{"a", `{"word":"t4ble"}`},
		{"a", `{"word":"` + strings.Repeat("t", 100000) + `"}`},
		{"a", `{"word":"table","none":true}`},
	}, seats)
	m.Play(`{"word":"table"}`)
	if v, _ := m.View(a); !strings.Contains(string(v), `"why":"shown"`) {
		t.Fatalf("the shown word did not end the round: %s", v)
	}
}

// Secrecy: Ghost hides nothing; both seats see the same row.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","lang":"de"}`)
	m.Auto(pick, 5, 3000)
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

// roomNew asks a room for a new linked table of Ghost.
func roomNew(t *testing.T, defs []kit.Def) (int, string) {
	t.Helper()
	r := room.New(room.Config{Games: defs, Rules: map[string]string{"ghost": Rules}})
	defer r.Close()
	hq := httptest.NewRequest(http.MethodPost, "http://room/api/new", strings.NewReader(`{"game":"ghost","opts":{"mode":"linked","lang":"en"}}`))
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
