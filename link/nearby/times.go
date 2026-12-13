package nearby

// The door of tools/times, which measures on the tablet how long the slow parts take. It changes nothing.

// TimesShake runs one whole key exchange of the pairing in this process: a guest that joins with guestCode and a
// host that takes hostCode, over a socket pair (Pair, as the radio's channels are), each side by the handshake
// the app runs (clientHandshake, serverHandshake). It returns the guest's error, else the host's.
func TimesShake(guestCode, hostCode string) error {
	a, b, err := Pair()
	if err != nil {
		return err
	}
	defer a.Close()
	defer b.Close()
	tag := Tag{1, 2, 3, 4}
	host := make(chan error, 1)
	go func() {
		c, _, err := serverHandshake(b, tag, func(byte) ([]byte, bool) { return []byte(hostCode), true },
			func(kind byte, secret []byte, proved bool) hostVerdict { return hostVerdict{ok: proved} })
		if c != nil {
			c.Close()
		}
		host <- err
	}()
	c, _, err := clientHandshake(a, tag, kindCode, []byte(guestCode))
	if c != nil {
		c.Close()
	} else {
		a.Close()
	}
	herr := <-host
	if err != nil {
		return err
	}
	return herr
}
