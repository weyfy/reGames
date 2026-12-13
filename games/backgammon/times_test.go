package backgammon

import "testing"

func TestTimesLimitIsThinkLimit(t *testing.T) {
	if TimesLimit != thinkLimit {
		t.Errorf("TimesLimit %v, thinkLimit %v", TimesLimit, thinkLimit)
	}
}
