package wordchain

import (
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gamespaper/games/wordtree"
	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
	"gamespaper/room"
)

// pick: a fitting word from the view, now and then "I have none".
func pick(v map[string]json.RawMessage, rnd *rand.Rand) string {
	var lang, need string
	var chain []string
	_ = json.Unmarshal(v["lang"], &lang)
	_ = json.Unmarshal(v["need"], &need)
	_ = json.Unmarshal(v["chain"], &chain)
	fits := Fits(lang, need, chain, rnd.Uint64())
	if len(fits) == 0 || rnd.IntN(8) == 0 {
		return `{"none":true}`
	}
	return `{"word":"` + strings.ToUpper(fits[rnd.IntN(len(fits))]) + `"}`
}

// TestLinked plays linked games to the end, as the room does; the tablet checks each view of each seat. The
// language passes through; a level does not.
func TestLinked(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		m := duotest.New(t, Def(), `{"mode":"linked","lang":"`+lang+`"}`)
		m.Play(`{"none":true}`)
		m.Hostile()
		m.Reload()
		n := m.Auto(pick, 1, 2000)
		_, p := m.View(0)
		t.Logf("%s: %d more actions, seat 0 %s", lang, n, p.Result)
		m.Again()
		m.Auto(pick, 3, 2000)
		m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","lang":"fr"}`, `{"mode":"linked","lang":"en","x":1}`)
	}
}

// Hostile seats: the wrong turn, a wrong type, a huge text, a letter that is no letter, a word for the other
// seat, and actions only the tablet game has are refused and change nothing.
func TestHostileSeats(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","lang":"en"}`)
	mover := m.Mover()
	other := 1 - mover
	b, _ := m.View(mover)
	var v map[string]json.RawMessage
	_ = json.Unmarshal(b, &v)
	var need string
	var chain []string
	_ = json.Unmarshal(v["need"], &need)
	_ = json.Unmarshal(v["chain"], &chain)
	good := `{"word":"` + Fits("en", need, chain, 1)[0] + `"}`
	before, _ := m.G.(kit.Game).Save()
	for _, c := range []struct {
		seat int
		act  string
	}{
		{other, good},                   // a word for the other seat: not this seat's turn
		{other, `{"none":true}`},        // giving up for the other seat
		{mover, `{"word":5}`},           // wrong type
		{mover, `{"word":["a"]}`},       // wrong type
		{mover, `{"none":"yes"}`},       // wrong type
		{mover, `{"word":"p4m"}`},       // a letter that is no letter
		{mover, `{"word":"pa\u0000m"}`}, // a control character
		{mover, `{"word":"ŝip"}`},       // a letter of another language
		{mover, `{"word":"` + strings.Repeat("x", 100000) + `"}`},
		{mover, `{"say":"` + strings.Repeat("x", 100000) + `"}`},
		{mover, `{"undo":true}`},
		{mover, `{"hint":true}`},
		{mover, `{"again":true}`},
		{2, good},
		{-1, good},
	} {
		if err := m.G.ActFor(c.seat, json.RawMessage(c.act)); err == nil {
			t.Errorf("seat %d: %.60s was taken", c.seat, c.act)
		}
		m.Check()
	}
	after, _ := m.G.(kit.Game).Save()
	if string(before) != string(after) {
		t.Fatal("a refused action changed the match")
	}
	m.Play(good)
}

// Secrecy: Word chain hides nothing; both seats see the same chain.
func TestSecrecy(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","lang":"de"}`)
	m.Auto(pick, 5, 2000)
	a, _ := m.View(0)
	b, _ := m.View(1)
	var va, vb map[string]json.RawMessage
	_ = json.Unmarshal(a, &va)
	_ = json.Unmarshal(b, &vb)
	for k := range va {
		if k != "duo" && string(va[k]) != string(vb[k]) {
			t.Errorf("the seats see %s differently", k)
		}
	}
}

// roomNew asks a room for a new linked table of Word chain.
func roomNew(t *testing.T, defs []kit.Def) (int, string) {
	t.Helper()
	r := room.New(room.Config{Games: defs, Rules: map[string]string{"wordchain": Rules}})
	defer r.Close()
	hq := httptest.NewRequest(http.MethodPost, "http://room/api/new", strings.NewReader(`{"game":"wordchain","opts":{"mode":"linked","lang":"en"}}`))
	hq.RemoteAddr, hq.Host = "[fd00::20]:40000", "[fd00::5]:8116"
	hq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, hq)
	body, _ := io.ReadAll(w.Result().Body)
	return w.Code, string(body)
}

// A room with the game makes the table (and builds the lists it needs); an older room without it says so in
// the words the tablet shows.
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

// The view's words are the words of the list, as the keys type them.
func TestChainWordsAreNormal(t *testing.T) {
	g := newOf(t, `{"mode":"two","lang":"de"}`, 8)
	for _, w := range g.View().(view).Chain {
		if n, ok := wordtree.Normal("de", w); !ok || n != w {
			t.Fatalf("%q", w)
		}
	}
}
