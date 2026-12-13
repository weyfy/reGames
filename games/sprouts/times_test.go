package sprouts

import "testing"

func TestTimesLimitIsThinkTime(t *testing.T) {
	if TimesLimit != thinkTime {
		t.Errorf("TimesLimit %v, thinkTime %v", TimesLimit, thinkTime)
	}
}
