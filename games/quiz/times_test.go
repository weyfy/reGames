package quiz

import "testing"

// The door of tools/times reads the bank the package read at its start.
func TestTimesBank(t *testing.T) {
	n, err := TimesBank()
	if err != nil || n != len(bank.all) || n == 0 {
		t.Fatalf("door %d %v, bank %d", n, err, len(bank.all))
	}
}
