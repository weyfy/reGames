package chess

import (
	"testing"
	"time"
)

func TestTimesLimitIsTheTopLevel(t *testing.T) {
	if want := time.Duration(levels[len(levels)-1].ms) * time.Millisecond; TimesLimit() != want || want <= 0 {
		t.Errorf("TimesLimit %v, the top level's ms %v", TimesLimit(), want)
	}
}
