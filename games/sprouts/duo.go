package sprouts

import (
	"encoding/json"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two tablets through the game room (kit/duo). Side 0 draws first. The room judges each
// line with this same code; the dots at the start pass through, and the game is marked linked: a call for a
// draw waits for the other side's answer, and while it waits, that side is the one to act; so does the
// other side asked to show the line it said fits (it draws the caller's line, or agrees).
var link = duo.Entry{
	Two: func(opts json.RawMessage) (json.RawMessage, error) {
		two, err := duo.Pass("dots")(opts)
		if err != nil {
			return nil, err
		}
		var o map[string]json.RawMessage
		if err := json.Unmarshal(two, &o); err != nil {
			return nil, err
		}
		o["linked"] = json.RawMessage("true")
		return json.Marshal(o)
	},
	Turn: func(g kit.Game) int {
		s := g.(*state)
		switch {
		case s.over():
			return -1
		case s.Call || s.Show:
			return 1 - s.turn()
		}
		return s.turn()
	},
	Winner: func(g kit.Game) int { return g.(*state).winner() },
	Acts:   []string{"pen", "start", "lift", "done", "draw", "agree", "fits", "show"},
}
