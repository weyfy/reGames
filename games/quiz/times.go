package quiz

// The door of tools/times, which measures on the tablet how long the slow parts take. It changes no play.

// TimesBank reads the embedded bank as the package does once at the helper's start (mustRead) and returns the
// number of its questions.
func TimesBank() (int, error) {
	b, err := readBank(BankFile)
	if err != nil {
		return 0, err
	}
	return len(b.all), nil
}
