package plakoto

import "testing"

// The door of tools/times gives the game's own constants.
func TestTimesConstants(t *testing.T) {
	if TimesLimit != thinkLimit || TimesLevels != levels {
		t.Fatalf("door %v %d, game %v %d", TimesLimit, TimesLevels, thinkLimit, levels)
	}
}
