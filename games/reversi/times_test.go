package reversi

import "testing"

func TestTimesLimitIsTheBudget(t *testing.T) {
	if TimesLimit() != budget[levels] || TimesLimit() <= 0 {
		t.Errorf("TimesLimit %v, budget[levels] %v", TimesLimit(), budget[levels])
	}
}
