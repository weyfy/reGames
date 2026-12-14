package starjumps

import (
	"encoding/json"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// link: the game on two tablets through the game room (kit/duo): two sides, both people, on the board the
// first tablet chose. Side 0 starts at the bottom and moves first; another game swaps the seats.
var link = duo.Entry{
	Two: two,
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.over {
			return -1
		}
		return s.turn
	},
	Winner: func(g kit.Game) int { return g.(*state).won() },
	Acts:   []string{"move"},
}

// two turns {"mode":"linked","board":…} into a game of two people.
func two(raw json.RawMessage) (json.RawMessage, error) {
	var o struct {
		Mode  string `json:"mode"`
		Board string `json:"board"`
	}
	if err := kit.Decode(raw, &o); err != nil || o.Mode != "linked" {
		return nil, kit.Errorf("bad options")
	}
	if o.Board == "" {
		o.Board = Star
	}
	return json.Marshal(options{Players: []table.Player{{Side: "near", Colour: 0}, {Side: "far", Colour: 1}},
		Board: o.Board, Finish: First})
}
