// Package nearby is play nearby: two tablets play a linked game over the radio for nearby devices (low
// energy), with no game room on the network and no network at all. One tablet hosts: its helper runs a game
// room in the process and serves it to its own lobby in memory and to the other tablet over one radio channel
// (an L2CAP channel with credit flow, PSM below). The other tablet joins with a six-digit code that the host
// shows. Every byte on the radio is encrypted after a key exchange; the code proves both ends. See
// docs/nearby.md.
//
// The radio sits behind Radio: the system's radio service (BlueZ, over the system message bus) and kernel
// sockets on a tablet, and a stand-in of socket pairs in tests (StandIn).
package nearby

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

// ServiceUUID marks the adverts of a hosting tablet: a random 128-bit id of this program (no assigned number).
const ServiceUUID = "4fbb1cf8-a542-4658-8ed1-81008d43e2dc"

// PSM is the channel number a hosting tablet listens on, in the range for programs (0x80 to 0xff).
const PSM = 0x00c5

// Version is the version of the nearby handshake and advert; a tablet with another one gets a plain text. Version
// 2 (G9d) is the SPAKE2 handshake; a tablet of version 1 hears "another version" and nothing of version 1 is spoken.
const Version byte = 2

// Addr is a radio address: six bytes (in the order people write them) and whether it is a random one.
type Addr struct {
	B      [6]byte
	Random bool
}

func (a Addr) Network() string { return "nearby" }

// String does not write the address: logs and texts never hold it.
func (a Addr) String() string { return "a nearby tablet" }

// Tag is the random mark of one hosting: a joined tablet finds the same host again by it.
type Tag [4]byte

// Peer is one hosting tablet the search heard.
type Peer struct {
	Addr    Addr
	Version byte
	Tag     Tag
	RSSI    int16 // signal strength in dBm; -127 (noRSSI) when the radio did not say
}

// beacon is what an advert carries in its service data: the version, then the tag.
func beacon(v byte, t Tag) []byte { return []byte{v, t[0], t[1], t[2], t[3]} }

func parseBeacon(b []byte) (byte, Tag, bool) {
	if len(b) < 5 {
		return 0, Tag{}, false
	}
	return b[0], Tag{b[1], b[2], b[3], b[4]}, true
}

var (
	ErrRadioOff = errors.New("Bluetooth is off")
	ErrNoRadio  = errors.New("this device has no Bluetooth")
)

// radioTime bounds one call to the radio service (Check, Advertise) in StartHost, Join and the host's advert
// after an absence: a service that does not answer ends the call with ErrNoRadio (review V, N-5). Atomic: a
// test shortens it while hostings of earlier tests may still end.
var radioTime atomic.Int64

func init() { radioTime.Store(int64(5 * time.Second)) }

// radioCall runs f with radioTime at most. When the time ran out (not ctx), the error is ErrNoRadio.
func radioCall(ctx context.Context, f func(context.Context) error) error {
	c, cancel := context.WithTimeout(ctx, time.Duration(radioTime.Load()))
	defer cancel()
	err := f(c)
	if err != nil && ctx.Err() == nil && errors.Is(c.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w (%v)", ErrNoRadio, err)
	}
	return err
}

// Radio is what play nearby needs of the radio. A Radio never switches the radio on or off, never pairs and
// never changes the device's name or whether others can find it.
type Radio interface {
	// Check returns nil when the radio is there and on, else ErrNoRadio or ErrRadioOff.
	Check(ctx context.Context) error
	// Advertise sends adverts with the given service data until stop is called or the process ends.
	Advertise(ctx context.Context, data []byte) (stop func(), err error)
	// Search reports every advert of a hosting tablet it hears until ctx ends. found runs on Search's
	// goroutine and may be called many times for one peer.
	Search(ctx context.Context, found func(Peer)) error
	// Listen opens the channel listener on PSM.
	Listen() (net.Listener, error)
	// Dial opens a channel to a.
	Dial(ctx context.Context, a Addr) (net.Conn, error)
}
