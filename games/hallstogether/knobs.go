package hallstogether

// The knobs of the game of two, one row per danger (easy, normal, hard). They work on top of the level of the
// game alone, from the game of two's own stream (gen.go); the walls stay the game alone's. balance_test.go
// holds the win rates they give.
type knob struct {
	ExtraFoes   int // sleeping foes added to each level, at least 5 steps from both starts
	KeeperPct   int // the deep keeper's health, in hundredths of its health in the game alone
	WanderEach  int // level ticks between two wandering foes (the game alone: 80 turns)
	ExtraPotion int // healing draughts added to each level
}

var knobs = [3]knob{
	{ExtraFoes: 0, KeeperPct: 100, WanderEach: 160, ExtraPotion: 0},
	{ExtraFoes: 2, KeeperPct: 140, WanderEach: 115, ExtraPotion: 0},
	{ExtraFoes: 0, KeeperPct: 115, WanderEach: 150, ExtraPotion: 0},
}
