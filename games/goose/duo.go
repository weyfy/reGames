package goose

import (
	"encoding/json"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// link: the game on two tablets through the game room (kit/duo): two people, the tablet throws the dice, the
// first goose on 63 wins. Seat 0 throws first; another game swaps the seats.
var link = duo.Entry{
	Two: two,
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.Now.Over {
			return -1
		}
		return s.Now.Turn
	},
	Winner: func(g kit.Game) int { return g.(*state).Now.Won },
	Acts:   []string{"roll"},
}

// two turns {"mode":"linked"} into a game of two people.
func two(raw json.RawMessage) (json.RawMessage, error) {
	var o struct {
		Mode string `json:"mode"`
	}
	if err := kit.Decode(raw, &o); err != nil || o.Mode != "linked" {
		return nil, kit.Errorf("bad options")
	}
	return json.Marshal(options{Players: []table.Player{{Side: "near", Colour: 0}, {Side: "far", Colour: 1}},
		Dice: table.DiceTablet, Finish: First})
}
