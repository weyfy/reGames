package hallstogether

import (
	"encoding/json"
	"strconv"
	"strings"

	"gamespaper/games/deephalls"
	"gamespaper/kit"
)

// Cell codes: four letters per tile, as in the game alone (games/deephalls, View), with one more thing:
//
//	2 thing: '@' this seat's hero, '&' the other hero; foes and things as in the game alone
//
// The view holds the shared sight: a tile is 'v' when either hero sees it now. It never holds an unseen tile,
// a trap nobody found, a thing on an unseen tile, a foe out of sight, the dice or, before the end, the dungeon
// number.

type foeView struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	HP    int    `json:"hp"`
	Max   int    `json:"max"`
	Harm  int    `json:"harm"`
	Might int    `json:"might"`
	Guard int    `json:"guard"`
	Awake bool   `json:"awake"`
	FromX int    `json:"fromX"`
	FromY int    `json:"fromY"`
}

type heroView struct {
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	X         int      `json:"x"`
	Y         int      `json:"y"`
	HP        int      `json:"hp"`
	Max       int      `json:"max"`
	Might     int      `json:"might"`
	Guard     int      `json:"guard"`
	Harm      int      `json:"harm"`
	Fallen    bool     `json:"fallen"`
	Following bool     `json:"following"`
	Pack      []string `json:"pack"` // the things by slot: "potion", "spark", "light"
}

type kindView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
}

type view struct {
	Mode     string     `json:"mode"`
	Seat     int        `json:"seat"`    // the seat this view is for
	Turn     int        `json:"turn"`    // whose turn it is
	Picking  bool       `json:"picking"` // seat 1 still picks its hero (two tablets)
	MyTurn   bool       `json:"myTurn"`  // this seat acts now: its turn, or the pick of seat 1; never after the end
	Seed     int        `json:"seed"`    // the dungeon number: 0 until the end
	Diff     int        `json:"diff"`
	DiffName string     `json:"diffName"`
	Depth    int        `json:"depth"`
	Depths   int        `json:"depths"`
	Ticks    int        `json:"ticks"`
	Gold     int        `json:"gold"`
	W        int        `json:"w"`
	H        int        `json:"h"`
	Cells    []string   `json:"cells"`
	Lit      string     `json:"lit"`
	Foes     []foeView  `json:"foes"`
	Heroes   []heroView `json:"heroes"`
	OnStairs bool       `json:"onStairs"` // a hero stands on the stairs
	CanDown  bool       `json:"canDown"`
	CanRest  bool       `json:"canRest"`
	Beside   bool       `json:"beside"`  // the heroes stand one step apart: Give works
	PackMax  int        `json:"packMax"` // the most a pack holds: a full pack takes no gift (the rules' bound)
	Log      []string   `json:"log"`
	Status   string     `json:"status"`
	Won      bool       `json:"won"`
	Lost     bool       `json:"lost"`
	Cause    string     `json:"cause"`
	Story    string     `json:"story"`
	Again    bool       `json:"again"`      // this seat asked for another run
	OtherAsk bool       `json:"otherAgain"` // the other seat asked
	Hall     []Run      `json:"hall"`
	Kinds    []kindView `json:"kinds"`
}

func (g *state) View() any { return g.ViewFor(g.Seat) }

// Seats: two tablets play a linked game; one tablet plays both seats.
func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) FirstSeat() int { return 0 }

// Outcome: the run of two has no winner among the seats: both win or both lose.
func (g *state) Outcome() (bool, int) {
	if g.Over != "" {
		return true, -1
	}
	return false, 0
}

func (g *state) Save() ([]byte, error) { return jsonMarshal(g) }

// text is a log line as seat sees it. On two tablets a seat reads its own lines and "you" for itself; on one
// tablet every line names the seats ("{0}", "{1}"), and the page puts the names in.
func (g *state) text(seat int, l line) string {
	if g.Mode != "linked" {
		return l.It
	}
	if l.W == seat {
		return l.Me
	}
	s := strings.ReplaceAll(l.It, "{"+strconv.Itoa(seat)+"}", "you")
	if strings.HasPrefix(s, "you") {
		s = "You" + s[3:]
	}
	return strings.ReplaceAll(s, ". you", ". You")
}

func (g *state) ViewFor(seat int) any {
	if seat != 0 && seat != 1 {
		seat = 0
	}
	v := g.visible()
	kinds := deephalls.FoeKinds()
	out := view{Mode: g.Mode, Seat: seat, Turn: g.Seat, Picking: len(g.Heroes) < 2, Diff: g.Diff,
		DiffName: deephalls.DiffName(g.Diff), Depth: g.Depth, Depths: Depths, Ticks: g.Turn, Gold: g.Gold, W: W, H: H,
		Foes: []foeView{}, Heroes: []heroView{}, Log: []string{}, Won: g.Over == "win", Lost: g.Over == "loss",
		Cause: g.Cause, Hall: g.Hall, Again: g.Again[seat], OtherAsk: g.Again[1-seat], Kinds: []kindView{}}
	if g.Over != "" {
		out.Seed = g.Seed
	}
	out.MyTurn = g.Over == "" && (out.Picking && seat == 1 || !out.Picking && g.Seat == seat)
	cells, lit := make([][]byte, W*H), []byte(strings.Repeat("0", W*H))
	for i := range cells {
		c := []byte("    ")
		if g.Seen[i] == '1' {
			c[0] = g.Map[i]
			if c[0] == tTrap {
				c[0] = tFloor
			}
			c[1] = 'r'
			if v[i] {
				c[1] = 'v'
			}
		}
		cells[i] = c
	}
	for s := range g.Heroes {
		h := &g.Heroes[s]
		r := h.kind().Sight
		for i, ok := range g.sightOf(s) {
			if ok {
				p := deephalls.At(i)
				st := '0' + deephalls.LightStep(p.X-h.X, p.Y-h.Y, r)
				if lit[i] == '0' || st < lit[i] {
					lit[i] = st
				}
			}
		}
	}
	for _, it := range g.Items {
		if i := (pos{X: it.X, Y: it.Y}).Index(); g.Seen[i] == '1' {
			cells[i][2] = deephalls.ItemCode(it.Kind)
		}
	}
	for _, f := range g.Foes {
		p := foePos(f)
		if !v[p.Index()] {
			continue
		}
		fk := kinds[f.Kind]
		cells[p.Index()][2] = byte('a' + f.Kind)
		if f.Awake {
			cells[p.Index()][2] = byte('A' + f.Kind)
		}
		fv := foeView{Kind: fk.ID, Name: fk.Name, X: f.X, Y: f.Y, HP: f.HP, Max: foeMax(f.Kind, g.Diff),
			Harm: deephalls.FoeHarm(f.Kind, g.Diff), Might: fk.Might, Guard: fk.Guard, Awake: f.Awake, FromX: -1, FromY: -1}
		// The trail shows only where it runs in sight: a tile nobody sees keeps its secrets.
		if from := (pos{X: f.FX, Y: f.FY}); from.In() && from != p && v[from.Index()] {
			cells[from.Index()][3] = 'x'
			fv.FromX, fv.FromY = from.X, from.Y
		}
		out.Foes = append(out.Foes, fv)
	}
	for s := range g.Heroes {
		h := &g.Heroes[s]
		mark := byte('&')
		if s == seat {
			mark = '@'
		}
		cells[h.at().Index()][2] = mark
		k := h.kind()
		out.Heroes = append(out.Heroes, heroView{Kind: h.Kind, Name: k.Name, X: h.X, Y: h.Y, HP: h.HP, Max: h.MaxHP,
			Might: h.Might, Guard: h.Guard, Harm: h.Harm, Fallen: h.fallen(), Following: h.Follow,
			Pack: append([]string{}, h.Pack...)})
		out.OnStairs = out.OnStairs || g.Map[h.at().Index()] == tStairs
	}
	out.Lit = string(lit)
	out.Cells = make([]string, W*H)
	for i, c := range cells {
		out.Cells[i] = string(c)
	}
	playing := g.Over == "" && len(g.Heroes) == 2
	out.CanDown = playing && g.atStairs()
	out.Beside = g.beside()
	out.PackMax = deephalls.PackMax
	out.CanRest = playing && !g.foesInSight(v) && !g.anyFallen() &&
		(g.Heroes[0].HP < g.Heroes[0].MaxHP || g.Heroes[1].HP < g.Heroes[1].MaxHP)
	for _, l := range g.Log {
		out.Log = append(out.Log, g.text(seat, l))
	}
	// The status: what the last action brought, at most its last two lines (the bar holds two).
	if n := min(max(g.Fresh, 1), 2, len(out.Log)); n > 0 {
		out.Status = strings.Join(out.Log[len(out.Log)-n:], " ")
	}
	for _, hk := range deephalls.Heroes() {
		out.Kinds = append(out.Kinds, kindView{ID: hk.ID, Name: hk.Name, About: hk.About})
	}
	tail := " Dungeon " + strconv.Itoa(g.Seed) + ", " + deephalls.DiffName(g.Diff) + "."
	kills := 0
	for s := range g.Heroes {
		kills += g.Heroes[s].Kills
	}
	did := " Together the heroes slew " + deephalls.Plural(kills, "foe", "foes") + " and found " + strconv.Itoa(g.Gold) + " gold."
	switch g.Over {
	case "win":
		out.Story = "The heart stone is lifted on depth " + strconv.Itoa(Depths) + " after " +
			deephalls.Plural(g.Turn, "tick", "ticks") + "." + did + tail
		out.Status = "You both won." + tail
	case "loss":
		out.Story = "The run ended on depth " + strconv.Itoa(g.Depth) + " of " + strconv.Itoa(Depths) + " after " +
			deephalls.Plural(g.Turn, "tick", "ticks") + ". Cause: " + g.Cause + "." + did + tail
		out.Status = "The halls won." + tail
	}
	return out
}

// maxView is the most bytes a view of the game of two can take: the cells, the light, the log and the hall.
const maxView = 64 << 10

// checkView checks one view that came from the room before the page gets it: the room is hostile input too.
func checkView(data json.RawMessage) error {
	if len(data) > maxView {
		return kit.Errorf("bad view: size")
	}
	var v view
	if err := kit.Decode(data, &v); err != nil {
		return kit.Errorf("bad view: %v", err)
	}
	badView := func(what string) error { return kit.Errorf("bad view: %s", what) }
	if v.Mode != "two" && v.Mode != "linked" {
		return badView("mode")
	}
	if v.Seat < 0 || v.Seat > 1 || v.Turn < 0 || v.Turn > 1 {
		return badView("seat")
	}
	if v.MyTurn != (!v.Won && !v.Lost && (v.Picking && v.Seat == 1 || !v.Picking && v.Turn == v.Seat)) {
		return badView("my turn")
	}
	if v.Diff < 0 || v.Diff > 2 || v.DiffName != deephalls.DiffName(v.Diff) || v.Depth < 1 || v.Depth > Depths ||
		v.Depths != Depths || v.W != W || v.H != H || v.Ticks < 0 || v.Ticks > maxTicks || v.Gold < 0 || v.Gold > 1000000 {
		return badView("numbers")
	}
	// The most a pack holds is the rules' bound: a view without it (a room of an older build) can not say why Give
	// rests, so it is a broken view and both tablets say what to update.
	if v.PackMax != deephalls.PackMax {
		return badView("pack")
	}
	if v.Won && v.Lost || v.Seed != 0 && !v.Won && !v.Lost || v.Seed < 0 || v.Seed > deephalls.MaxSeed ||
		(v.Won || v.Lost) && v.Seed == 0 || !causes[v.Cause] || v.Lost != (v.Cause != "") {
		return badView("end")
	}
	if len(v.Cells) != W*H {
		return badView("cells")
	}
	things := " @&" + "!?=/]$*"
	for k := range deephalls.FoeKinds() {
		things += string(rune('a'+k)) + string(rune('A'+k))
	}
	for _, c := range v.Cells {
		if len(c) != 4 {
			return badView("cells")
		}
		switch {
		case c[0] == ' ' && c != "    ",
			c[0] != ' ' && (!strings.ContainsRune(deephalls.Tiles, rune(c[0])) || c[0] == tTrap),
			c[1] != ' ' && c[1] != 'r' && c[1] != 'v', (c[0] == ' ') != (c[1] == ' '),
			!strings.ContainsRune(things, rune(c[2])), c[3] != ' ' && c[3] != 'x':
			return badView("cells")
		}
	}
	if len(v.Lit) != W*H {
		return badView("light")
	}
	for i := range v.Lit {
		if v.Lit[i] < '0' || v.Lit[i] > '3' || (v.Lit[i] != '0') != (v.Cells[i][1] == 'v') {
			return badView("light")
		}
	}
	onMap := func(x, y int) bool { return (pos{X: x, Y: y}).In() }
	if len(v.Foes) > foeBound(v.Diff) {
		return badView("foes")
	}
	kinds := deephalls.FoeKinds()
	for _, f := range v.Foes {
		k := -1
		for n, fk := range kinds {
			if fk.ID == f.Kind {
				k = n
			}
		}
		if k < 0 || f.Name != kinds[k].Name || !onMap(f.X, f.Y) || f.Max < 1 || f.Max > 999 || f.HP < 1 || f.HP > f.Max ||
			(f.FromX != -1 || f.FromY != -1) && !onMap(f.FromX, f.FromY) {
			return badView("foes")
		}
	}
	if len(v.Heroes) != 2 && !(v.Picking && len(v.Heroes) == 1) || v.Picking && len(v.Heroes) != 1 {
		return badView("heroes")
	}
	for _, h := range v.Heroes {
		k, ok := deephalls.HeroOf(h.Kind)
		if !ok || h.Name != k.Name || !onMap(h.X, h.Y) || h.Max < 1 || h.Max > 99 || h.HP < 0 || h.HP > h.Max ||
			h.Fallen != (h.HP == 0) || h.Might < 0 || h.Might > 9 || h.Guard < 0 || h.Guard > 12 || h.Harm < 1 ||
			h.Harm > 9 || len(h.Pack) > deephalls.PackMax {
			return badView("heroes")
		}
		for _, it := range h.Pack {
			if !deephalls.PackKind(it) {
				return badView("heroes")
			}
		}
	}
	// Each hero's letter stands once, on its hero's place: '@' this seat's, '&' the partner's. One hero
	// follows at most, and never a fallen one.
	marks := map[byte]int{}
	for _, c := range v.Cells {
		if c[2] == '@' || c[2] == '&' {
			marks[c[2]]++
		}
	}
	for s, h := range v.Heroes {
		mark := byte('&')
		if s == v.Seat {
			mark = '@'
		}
		if v.Cells[(pos{X: h.X, Y: h.Y}).Index()][2] != mark {
			return badView("heroes")
		}
		if h.Following && (h.Fallen || s == 1 && v.Heroes[0].Following) {
			return badView("heroes")
		}
	}
	if marks['@']+marks['&'] != len(v.Heroes) { // and no letter stands anywhere else
		return badView("heroes")
	}
	// Beside: only two heroes on tiles that touch, and always when they stand in one row or one column (a
	// diagonal may go round a corner: the map decides, not this check).
	near, straight := false, false
	if len(v.Heroes) == 2 {
		a, b := pos{X: v.Heroes[0].X, Y: v.Heroes[0].Y}, pos{X: v.Heroes[1].X, Y: v.Heroes[1].Y}
		near = deephalls.Near(a, b)
		straight = near && (a.X == b.X || a.Y == b.Y)
	}
	if v.Beside && !near || straight && !v.Beside {
		return badView("heroes")
	}
	if (v.Again || v.OtherAsk) && !v.Won && !v.Lost {
		return badView("end")
	}
	if len(v.Log) > maxLog || len(v.Status) > 400 || len(v.Story) > 600 {
		return badView("words")
	}
	for _, l := range v.Log {
		if len(l) > 300 {
			return badView("words")
		}
	}
	if len(v.Hall) > deephalls.MaxHall {
		return badView("hall")
	}
	for _, r := range v.Hall {
		if !causes[r.Cause] || r.Won != (r.Cause == "") || r.Seed < 1 || r.Seed > deephalls.MaxSeed ||
			r.Diff < 0 || r.Diff > 2 || r.Depth < 1 || r.Depth > Depths || r.Turns < 0 || r.Turns > maxTicks ||
			r.Gold < 0 || r.Gold > 1000000 {
			return badView("hall")
		}
		for _, k := range r.Heroes {
			if _, ok := deephalls.HeroOf(k); !ok {
				return badView("hall")
			}
		}
	}
	if len(v.Kinds) > 3 {
		return badView("kinds")
	}
	for _, k := range v.Kinds {
		if _, ok := deephalls.HeroOf(k.ID); !ok || len(k.About) > 300 {
			return badView("kinds")
		}
	}
	return nil
}
