package nearby

import (
	"errors"
	"testing"
)

// The door of tools/times returns what the two handshakes return: both done with one code, the wrong code with
// another.
func TestTimesShake(t *testing.T) {
	if err := TimesShake("482913", "482913"); err != nil {
		t.Fatalf("one code: %v", err)
	}
	if err := TimesShake("482913", "111111"); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("two codes: %v", err)
	}
}
