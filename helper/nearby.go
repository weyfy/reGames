package main

// Play nearby (docs/nearby.md): two tablets play together over the radio for nearby devices, with no game room
// on the network. The tablet that shows a code runs a game room in this process (room.Room) and serves it to
// its own lobby in memory and to the other tablet over the radio (link/nearby); the tablet that types the code
// reaches that room through the radio. Both lobbies are the usual link.Hall with the room address
// link.NearbyAddress: inviting, playing and Again work as with a game room on the network. Nothing of it runs
// before a tap on Show a code or Type a code, and all of it ends with Stop, with the app, or with the helper.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"

	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/link/nearby"
	"gamespaper/room"
)

const (
	inNearby  = 63  // {do: show|type|stop, code}
	outNearby = 163 // nearbyView
)

type nearbyMsg struct {
	Do   string `json:"do"`
	Code string `json:"code,omitempty"`
}

// nearbyView is what the Play nearby card shows. State: off, starting, showing (the code is on screen and no
// tablet came yet), here (the other tablet came with the code), looking (typing side: search and code check),
// joined, away (the other tablet came, and has had no channel open for a few seconds: asleep, or out of range).
type nearbyView struct {
	State string `json:"state"`
	Code  string `json:"code,omitempty"`
	Text  string `json:"text"`
	Error bool   `json:"error"`
}

// nearbyState is one session of play nearby; seq tells a late result of an ended session from a live one.
type nearbyState struct {
	mode   string // "", "starting", "hosting", "looking", "joined"
	seq    uint64
	host   *nearby.Host
	rm     *room.Room
	srv    *http.Server
	join   *nearby.Joiner
	cancel context.CancelFunc
	dial   *link.NearbyDial // the way of this tablet's lobby and games to the room
	after  string           // the session ended from the other side: the lobby says it too (until the next tap)
	text   string
	err    bool
}

// The screen's words (docs/nearby.md, "Screen words").
const (
	nearShowText     = "On the other tablet: Together, Play nearby, Type a code. Keep the two tablets close."
	nearHereText     = "The other tablet is here."
	nearLookText     = link.NearLooking
	nearStartText    = "Getting ready …"
	nearOffText      = "Bluetooth is off. Switch it on in the tablet's dropdown menu, then tap again."
	nearNoRadioText  = "This tablet has no Bluetooth."
	nearNobodyText   = "No tablet with a code found. Hold the tablets close, check that the other shows its code and that Bluetooth is on on both."
	nearNoAnswerText = "The other tablet did not answer. Bring the two tablets closer and try again."
	nearTwoText      = "Two tablets nearby show a code. Move away from the other one, or try again in a minute."
	nearWrongText    = "The code is not right. Look at the other tablet and type it again."
	nearBusyText     = "That tablet plays with another tablet already."
	nearVersionText  = "The other tablet has another version of Games. Update Games on both tablets to play nearby."
	nearTriesText    = "Too many tries to get in failed. Play nearby stopped: tap Show a code for a new code."
	nearTriedText    = "A tablet nearby tried to get in and did not."
	nearFailText     = "Play nearby did not start. Tap again."
	nearLeftText     = "The other tablet left."
	nearStoppedText  = link.NearStopped
	nearYouText      = "You stopped play nearby."
	nearGoneText     = "The other tablet is gone. Show a code to play again."
	nearWaitText     = "Nobody typed the code. Show a code again."
	nearNameText     = "Give this tablet a name first, in Settings."
	nearDigitsText   = "A code is six digits."
)

// nearbyText turns an error of link/nearby into words for the screen.
func nearbyText(err error) string {
	switch {
	case errors.Is(err, nearby.ErrRadioOff):
		return nearOffText
	case errors.Is(err, nearby.ErrNoRadio):
		return nearNoRadioText
	case errors.Is(err, nearby.ErrNobody):
		return nearNobodyText
	case errors.Is(err, nearby.ErrTwoHosts):
		return nearTwoText
	case errors.Is(err, nearby.ErrNoAnswer):
		return nearNoAnswerText
	case errors.Is(err, nearby.ErrWrongCode):
		return nearWrongText
	case errors.Is(err, nearby.ErrBusy):
		return nearBusyText
	case errors.Is(err, nearby.ErrVersion):
		return nearVersionText
	case errors.Is(err, nearby.ErrTooManyTries):
		return nearTriesText
	case errors.Is(err, nearby.ErrLeft):
		return nearLeftText
	case errors.Is(err, nearby.ErrStopped):
		return nearStoppedText
	case errors.Is(err, nearby.ErrGone):
		return nearGoneText
	case errors.Is(err, nearby.ErrNobodyJoined):
		return nearWaitText
	}
	return nearFailText
}

// hallSet: the settings of the lobby: the room of play nearby while a session runs, else room.json's.
func (s *server) hallSet() link.Settings {
	set := s.room
	if m := s.near.mode; m == "hosting" || m == "joined" {
		set.Address, set.Start, set.Label, set.Near = link.NearbyAddress, "", link.NearbyLabel, s.near.dial
	}
	return set
}

func (s *server) nearbyMsg(body string) {
	var m nearbyMsg
	if err := kit.Decode([]byte(body), &m); err != nil {
		s.out(outNotice, notice{"The screen sent a message the helper does not read.", true})
		return
	}
	switch m.Do {
	case "show":
		if s.near.mode == "" {
			s.startHosting()
		}
	case "type":
		if s.near.mode == "" {
			if !nearby.ValidCode(m.Code) {
				s.near.text, s.near.err = nearDigitsText, true
			} else {
				s.startJoin(m.Code)
			}
		}
	case "stop":
		s.endNearby("", false)
	default:
		s.out(outNotice, notice{"unknown message of play nearby", false})
	}
	s.sendNearby()
	s.sendLobby()
}

// ensureKey: the lobby needs this tablet's device key and a name; the first session makes the key.
func (s *server) ensureKey() error {
	if s.room.Key != "" {
		return nil
	}
	next := s.room
	next.Key = link.NewKey()
	if err := link.SaveSettings(s.st.dir, next); err != nil {
		return err
	}
	s.room = link.LoadSettings(s.st.dir)
	return nil
}

// begin leaves a lobby of a game room on the network: one lobby at a time.
func (s *server) begin(mode string) (uint64, context.Context, error) {
	if s.room.Name == "" {
		return 0, nil, errors.New(nearNameText)
	}
	if err := s.ensureKey(); err != nil {
		return 0, nil, errors.New(nearFailText) // the device key was not saved: the card says to tap again
	}
	if s.hall.On() {
		s.leaveHall()
	}
	s.near.seq++
	ctx, cancel := context.WithCancel(context.Background())
	s.near.mode, s.near.cancel, s.near.text, s.near.err, s.near.after = mode, cancel, "", false, ""
	return s.near.seq, ctx, nil
}

func (s *server) startHosting() {
	seq, ctx, err := s.begin("starting")
	if err != nil {
		s.near.text, s.near.err = err.Error(), true
		return
	}
	radio := s.radio
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		h, err := nearby.StartHost(ctx, nearby.HostConfig{Radio: radio, Code: s.nearCode, Grace: s.nearGrace,
			GoneAfter: s.nearGone, Wait: s.nearWait}, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.near.seq == seq {
				s.nearChanged()
			}
		})
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.near.seq != seq || ctx.Err() != nil {
			if h != nil {
				go h.Close()
			}
			return
		}
		if err != nil {
			s.near.mode, s.near.text, s.near.err = "", nearbyText(err), true
			s.sendNearby()
			s.sendLobby()
			return
		}
		rm := room.New(room.Config{Games: s.tabletDefs(), MaxTables: 4,
			Allow:      []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32"), netip.MustParsePrefix("169.254.7.2/32")},
			LobbyAllow: []netip.Addr{netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("169.254.7.2")}})
		srv := rm.Server()
		s.near.mode, s.near.host, s.near.rm, s.near.srv = "hosting", h, rm, srv
		s.wg.Add(2)
		go func() { defer s.wg.Done(); srv.Serve(h) }()
		go func() {
			defer s.wg.Done()
			<-h.Done()
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.near.seq == seq && h.Err() != nil {
				s.endNearby(nearbyText(h.Err()), true)
				s.sendNearby()
				s.sendLobby()
			}
		}()
		s.near.dial = &link.NearbyDial{Dial: h.DialLocal, Away: func() bool { st := h.State(); return st.Joined && st.Away }}
		s.connectNearby()
	}()
}

func (s *server) startJoin(code string) {
	seq, ctx, err := s.begin("looking")
	if err != nil {
		s.near.text, s.near.err = err.Error(), true
		return
	}
	j := nearby.NewJoiner(s.radio)
	if s.nearSearch > 0 {
		j.Search, j.Refind = s.nearSearch, s.nearSearch
	}
	if s.nearGrace > 0 {
		j.Grace = s.nearGrace
	}
	if s.nearGone > 0 {
		j.GoneAfter = s.nearGone
	}
	if s.nearDial > 0 {
		j.DialTime = s.nearDial
	}
	// Away turns: the card says it ("Looking for the other tablet…", the game stays).
	j.Changed = func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.near.seq == seq {
			s.nearChanged()
		}
	}
	s.near.join = j
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		err := j.Join(ctx, code)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.near.seq != seq || ctx.Err() != nil {
			j.Close()
			return
		}
		if err != nil {
			j.Close()
			s.near.mode, s.near.join, s.near.text, s.near.err = "", nil, nearbyText(err), true
			s.sendNearby()
			s.sendLobby()
			return
		}
		s.near.mode = "joined"
		dial := j.Dial
		if w := s.nearWrap; w != nil {
			dial = func(ctx context.Context) (net.Conn, error) {
				c, err := j.Dial(ctx)
				if err != nil {
					return nil, err
				}
				return w(c), nil
			}
		}
		s.near.dial = &link.NearbyDial{Dial: dial, Away: j.Away}
		s.connectNearby()
		// The other tablet stops (its goodbye, or nobody listens there any more): the session ends here too.
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			<-j.Done()
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.near.seq == seq && j.Err() != nil {
				s.endNearby(nearbyText(j.Err()), true)
				s.sendNearby()
				s.sendLobby()
			}
		}()
	}()
}

// connectNearby: the session runs; the lobby connects to its room.
func (s *server) connectNearby() {
	s.stopHall()
	s.hall.SetSettings(s.hallSet())
	if err := s.hall.Connect(); err != nil {
		s.near.text, s.near.err = err.Error(), true
	}
	s.hallThink()
	s.sendNearby()
	s.sendLobby()
}

// endNearby ends the session (Stop, the end of the app, a hosting that ended by itself): the lobby leaves (the
// other tablet hears it), then the room, the advert, the listener and every channel close. text stays on the card.
func (s *server) endNearby(text string, isErr bool) {
	n := &s.near
	if n.mode == "" {
		if text != "" {
			n.text, n.err = text, isErr
		}
		return
	}
	n.seq++
	if n.cancel != nil {
		n.cancel()
	}
	// The games of the session end with the card's sentence; the lobby says it too when the other tablet ended it.
	on := n.mode == "joined" || n.mode == "hosting" && n.host.State().Joined
	after := ""
	if on && isErr {
		after = text
	}
	if on {
		gt := text
		if gt == "" {
			gt = nearYouText
		}
		s.endNearbyGames(gt)
	}
	var tell func()
	if s.hall.Settings().Address == link.NearbyAddress {
		s.stopHall()
		tell = s.hall.Leave()
	}
	h, rm, srv, j := n.host, n.rm, n.srv, n.join
	*n = nearbyState{seq: n.seq, text: text, err: isErr, after: after}
	s.hall.SetSettings(s.room)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.rescue("")
		if tell != nil {
			tell()
		}
		// The host first: its goodbye reaches the other tablet inside the sealed channel before the room
		// closes the channels.
		if h != nil {
			h.Close()
		}
		if rm != nil {
			rm.Close()
		}
		if srv != nil {
			srv.Close()
		}
		if j != nil {
			j.Close()
		}
	}()
}

// endNearbyGames ends every open game of play nearby with text: it does not wait for a room that is gone.
func (s *server) endNearbyGames(text string) {
	for id, e := range s.games {
		p, ok := e.g.(*link.Paired)
		if !ok || !p.Nearby() || p.Ended() {
			continue
		}
		s.stopThinking(e)
		p.End(text)
		e.seq++
		s.sendView(id, e)
	}
}

func (s *server) tabletDefs() []kit.Def {
	var out []kit.Def
	for _, id := range tablets(s.order) {
		out = append(out, s.defs[id])
	}
	return out
}

// nearChanged: the session's state turned (the other tablet came, went away, came back): the card, and every
// open game of play nearby ("Looking for the other tablet…" follows the radio).
func (s *server) nearChanged() {
	s.sendNearby()
	for id, e := range s.games {
		if p, ok := e.g.(*link.Paired); ok && p.Nearby() && !p.Ended() {
			s.sendView(id, e)
		}
	}
}

func (s *server) sendNearby() {
	v := nearbyView{State: "off", Text: s.near.text, Error: s.near.err}
	switch s.near.mode {
	case "starting":
		v.State, v.Text = "starting", nearStartText
	case "looking":
		v.State, v.Text = "looking", nearLookText
	case "joined":
		v.State, v.Text = "joined", nearHereText
		if s.near.join.Away() {
			v.State, v.Text = "away", nearLookText
		}
	case "hosting":
		st := s.near.host.State()
		v.State, v.Code, v.Text = "showing", st.Code, nearShowText
		if st.Tries > 0 {
			// A wrong code, or a caller that said nothing, broke off (security review S, S-3) or spoke another
			// version (check review X, M-1).
			v.Text = nearTriedText
		}
		if st.Joined {
			v.State, v.Code, v.Text = "here", "", nearHereText
		}
		if st.Joined && st.Away {
			v.State, v.Text = "away", nearLookText
		}
	}
	s.out(outNearby, v)
}
