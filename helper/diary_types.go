package main

// The play diary (docs/diary.md): the types every build knows, so the hooks in main.go, records.go and
// together.go compile with and without it. The diary itself is helper/diary.go, built only with the build tag
// `diary` (DIARY=1 ./build.sh); without the tag helper/diary_off.go stands in and does nothing. This file holds
// no file name, no text of an event and no check: only numbers and the shapes of the fields.

import "errors"

const (
	inDiary  = 9   // {do: on|off|delete|hello|redraw|turn|setting, side, key, value}: only a diary build answers
	outDiary = 107 // {built, on, bytes}: only a diary build sends it, so a plain build's Settings show no line
)

// appVersion is the app's version; build.sh sets it from VERSION (-X main.appVersion=...). A test build says "dev".
var appVersion = "dev"

// errNoDiary: what every diary function of a build without the tag says.
var errNoDiary = errors.New("no diary in this build")

// dKind is the kind of an event. The names are in diary.go; a number outside them is refused.
type dKind uint8

const (
	evOpen dKind = iota + 1
	evClose
	evStart
	evEnd
	evLeft
	evError
	evSetting
	evRoom
)

// dKey names a field of an event. The names and the values each one takes are in diary.go.
type dKey uint8

const (
	fGame      dKey = iota + 1 // a game id of this build
	fApp                       // the app's version
	fDiary                     // a diary build (always true where a diary is written)
	fSide                      // the tablet on its side
	fOpts                      // the New sheet's choices, through the allow list
	fSeats                     // the seats, each "person" or "tablet"
	fLevels                    // the tablet seats' levels
	fLink                      // one (this tablet) or room (two tablets)
	fSecs                      // seconds
	fActs                      // the person's taps the game took
	fReplies                   // moves of the tablet seat or of the other tablet
	fResult                    // win, loss, draw, none: for the person at this tablet
	fWinner                    // the seat number that won
	fDraw                      // the game ended in a draw
	fResumed                   // the play went on with a saved game
	fSaved                     // a save stays
	fBy                        // how a game was left: back, new, away, close
	fRedraws                   // Redraw taps
	fRules                     // Rules opened
	fUndos                     // Undo taps
	fRefused                   // taps the helper said no to
	fTurns                     // rotations
	fWaitMs                    // milliseconds the page waited for the tablet seat, summed
	fWaitMaxMs                 // the longest of those waits
	fWhat                      // an error's or a room event's fixed kind
	fKey                       // a setting's key
	fValue                     // a setting's new value
	fFails                     // diary writes that failed this run
	fDropped                   // events dropped this run (the diary could not be written for long)
	fKeyEnd                    // the end of the list
)

// dField is one field of an event: a number, a flag, a value from the key's fixed list, a list of numbers or of
// such values, or the New sheet's choices. Build one with dNum, dFlag, dPick, dNums, dPicks or (in diary.go)
// dOptsOf; the diary checks each against its key before the event goes in.
type dField struct {
	k    dKey
	t    uint8 // 1 num, 2 flag, 3 pick, 4 nums, 5 picks, 6 opts
	n    int64
	b    bool
	s    string
	ns   []int64
	ss   []string
	opts []dOpt
}

// dOpt is one choice of a New sheet as the diary keeps it.
type dOpt struct {
	key string
	t   uint8 // 1 num, 2 flag, 3 pick
	n   int64
	b   bool
	s   string
}

func dNum(k dKey, n int64) dField   { return dField{k: k, t: 1, n: n} }
func dFlag(k dKey, b bool) dField   { return dField{k: k, t: 2, b: b} }
func dPick(k dKey, v string) dField { return dField{k: k, t: 3, s: v} }
func dNums(k dKey, ns []int64) dField {
	return dField{k: k, t: 4, ns: append([]int64{}, ns...)}
}
func dPicks(k dKey, vs []string) dField {
	return dField{k: k, t: 5, ss: append([]string{}, vs...)}
}
