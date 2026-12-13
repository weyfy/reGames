package nearby

// The real radio: the system's radio service (BlueZ) over the system message bus for adverts and the search,
// kernel channel sockets for the data. Each advert and each search has its own bus connection: when it closes,
// or the process ends in any way, the service ends that advert or search by itself.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	bluez        = "org.bluez"
	ifAdapter    = "org.bluez.Adapter1"
	ifDevice     = "org.bluez.Device1"
	ifAdvManager = "org.bluez.LEAdvertisingManager1"
	ifAdvert     = "org.bluez.LEAdvertisement1"
	ifProps      = "org.freedesktop.DBus.Properties"
	ifObjects    = "org.freedesktop.DBus.ObjectManager"
	advertPath   = objPath("/gamespaper/nearby/advert")
)

// BlueZ is the Radio of a tablet.
type BlueZ struct {
	// AdvertMs is the advert interval in milliseconds while hosting (0: the system's own).
	AdvertMs uint32
	// Trace, when set, hears what a search sees (for the radio probe; nil in the app).
	Trace func(string)
}

func (z *BlueZ) trace(f string, a ...any) {
	if z.Trace != nil {
		z.Trace(fmt.Sprintf(f, a...))
	}
}

// adapter finds the first radio adapter that can advertise; it returns its path, whether it is on, and the
// unique bus name of the radio service that answered (the only sender whose signals a search takes).
func adapter(ctx context.Context, b *bus) (objPath, bool, string, error) {
	r, err := b.call(ctx, bluez, "/", ifObjects, "GetManagedObjects", "")
	if err != nil {
		var be *busError
		if errors.As(err, &be) && strings.Contains(be.Name, "ServiceUnknown") {
			return "", false, "", ErrNoRadio
		}
		return "", false, "", err
	}
	if len(r.body) != 1 {
		return "", false, "", ErrNoRadio
	}
	objs, _ := r.body[0].(dict)
	best := objPath("")
	on := false
	for _, o := range objs {
		path, _ := o[0].(objPath)
		ifs, _ := o[1].(dict)
		var ad map[string]variant
		adv := false
		for _, i := range ifs {
			switch i[0] {
			case ifAdapter:
				ad = props(i[1])
			case ifAdvManager:
				adv = true
			}
		}
		if ad == nil || !adv {
			continue
		}
		if best == "" || path < best {
			best = path
			on, _ = ad["Powered"].v.(bool)
		}
	}
	if best == "" {
		return "", false, "", ErrNoRadio
	}
	return best, on, r.sender, nil
}

func (z *BlueZ) open(ctx context.Context, h func(*message)) (*bus, objPath, string, error) {
	b, err := openBus(ctx, h)
	if err != nil {
		return nil, "", "", ErrNoRadio
	}
	path, on, owner, err := adapter(ctx, b)
	if err != nil {
		b.close()
		return nil, "", "", err
	}
	if !on {
		b.close()
		return nil, "", "", ErrRadioOff
	}
	return b, path, owner, nil
}

func (z *BlueZ) Check(ctx context.Context) error {
	b, _, _, err := z.open(ctx, nil)
	if err == nil {
		b.close()
	}
	return err
}

// Advertise exports one advert object on its own bus connection and registers it. stop unregisters it and
// closes the connection; the service also drops the advert when the connection ends without that.
func (z *BlueZ) Advertise(ctx context.Context, data []byte) (func(), error) {
	b, err := openBus(ctx, nil)
	if err != nil {
		return nil, ErrNoRadio
	}
	path, on, _, err := adapter(ctx, b)
	if err != nil || !on {
		b.close()
		if err == nil {
			err = ErrRadioOff
		}
		return nil, err
	}
	all := dict{
		{"Type", variant{"s", "peripheral"}},
		{"ServiceData", variant{"a{sv}", dict{{ServiceUUID, variant{"ay", append([]byte{}, data...)}}}}},
	}
	if z.AdvertMs > 0 {
		all = append(all, [2]any{"MinInterval", variant{"u", z.AdvertMs}}, [2]any{"MaxInterval", variant{"u", z.AdvertMs + z.AdvertMs/2}})
	}
	b.setHandler(func(m *message) { serveAdvert(b, m, all) })
	if _, err := b.call(ctx, bluez, path, ifAdvManager, "RegisterAdvertisement", "oa{sv}", advertPath, dict{}); err != nil {
		if z.AdvertMs > 0 {
			// An older service may not know the interval: once more without it.
			all = all[:2]
			b.setHandler(func(m *message) { serveAdvert(b, m, all) })
			_, err = b.call(ctx, bluez, path, ifAdvManager, "RegisterAdvertisement", "oa{sv}", advertPath, dict{})
		}
		if err != nil {
			b.close()
			return nil, err
		}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			b.call(c, bluez, path, ifAdvManager, "UnregisterAdvertisement", "o", advertPath)
			cancel()
			b.close()
		})
	}, nil
}

// serveAdvert answers the service's calls to the advert object: its properties, and Release.
func serveAdvert(b *bus, m *message, all dict) {
	if m.typ != mCall {
		return
	}
	if m.path != advertPath {
		b.replyError(m, "org.freedesktop.DBus.Error.UnknownObject", "no such object")
		return
	}
	switch {
	case m.iface == ifProps && m.member == "GetAll":
		b.reply(m, "a{sv}", all)
	case m.iface == ifProps && m.member == "Get" && len(m.body) == 2:
		name, _ := m.body[1].(string)
		for _, p := range all {
			if p[0] == name {
				b.reply(m, "v", p[1])
				return
			}
		}
		b.replyError(m, "org.freedesktop.DBus.Error.InvalidArgs", "no such property")
	case m.iface == ifAdvert && m.member == "Release":
		b.reply(m, "")
	case m.iface == "org.freedesktop.DBus.Introspectable" && m.member == "Introspect":
		b.reply(m, "s", `<node><interface name="org.bluez.LEAdvertisement1"><method name="Release"/></interface></node>`)
	default:
		b.replyError(m, "org.freedesktop.DBus.Error.UnknownMethod", "no such method")
	}
}

// Search turns on discovery for this client only (the service ends it when the connection closes) and
// reports adverts that carry ServiceUUID. With duplicate data on, every advert heard gives a signal.
func (z *BlueZ) Search(ctx context.Context, found func(Peer)) error {
	sig := make(chan *message, 64)
	// Any program on the bus may send this one a signal of its own (S-9): only the radio service's are taken,
	// known by the unique name that answered GetManagedObjects (read again with every list of devices).
	var omu sync.Mutex
	owner := ""
	b, path, first, err := z.open(ctx, func(m *message) {
		omu.Lock()
		from := owner
		omu.Unlock()
		if m.typ != mSignal || m.sender == "" || m.sender != from {
			return
		}
		select {
		case sig <- m:
		default: // a crowded room: drop, the next advert comes soon
		}
	})
	if err != nil {
		return err
	}
	defer b.close()
	omu.Lock()
	owner = first
	omu.Unlock()
	ns := string(path)
	for _, rule := range []string{
		"type='signal',sender='org.bluez',interface='org.freedesktop.DBus.ObjectManager',member='InterfacesAdded'",
		"type='signal',sender='org.bluez',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged',path_namespace='" + ns + "'",
	} {
		if _, err := b.call(ctx, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "AddMatch", "s", rule); err != nil {
			return err
		}
	}
	filter := dict{{"Transport", variant{"s", "le"}}, {"DuplicateData", variant{"b", true}}}
	if _, err := b.call(ctx, bluez, path, ifAdapter, "SetDiscoveryFilter", "a{sv}", filter); err != nil {
		return err
	}
	if _, err := b.call(ctx, bluez, path, ifAdapter, "StartDiscovery", ""); err != nil {
		return err
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		b.call(c, bluez, path, ifAdapter, "StopDiscovery", "")
		cancel()
	}()
	addrs := map[objPath]Addr{} // device paths whose address this search read
	asked := map[objPath]time.Time{}
	// report passes on a device whose service data names play nearby.
	report := func(dev objPath, a Addr, sd variant, rssi variant) {
		data, ok := props(sd.v)[ServiceUUID]
		if !ok {
			return
		}
		raw, _ := data.v.([]byte)
		v, tag, ok := parseBeacon(raw)
		if !ok {
			return
		}
		r := rssiOf(rssi)
		z.trace("heard a hosting tablet, version %d", v)
		found(Peer{Addr: a, Version: v, Tag: tag, RSSI: r})
	}
	// The service sends a signal for a device it knows already only when its data or its signal strength
	// changes much; so the search also reads the list of devices once a second. A device has a signal strength
	// there only once this search (or another one running now) heard it.
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-b.closed():
			return errors.New("the radio service went away")
		case <-tick.C:
			c, cancel := context.WithTimeout(ctx, 2*time.Second)
			r, err := b.call(c, bluez, "/", ifObjects, "GetManagedObjects", "")
			cancel()
			if err != nil || len(r.body) != 1 {
				continue
			}
			omu.Lock()
			owner = r.sender
			omu.Unlock()
			objs, _ := r.body[0].(dict)
			for _, o := range objs {
				dev, _ := o[0].(objPath)
				if !strings.HasPrefix(string(dev), ns+"/") {
					continue
				}
				ifs, _ := o[1].(dict)
				for _, i := range ifs {
					if i[0] != ifDevice {
						continue
					}
					all := props(i[1])
					sd, ok1 := all["ServiceData"]
					rssi, ok2 := all["RSSI"]
					if !ok1 || !ok2 {
						continue
					}
					s, _ := all["Address"].v.(string)
					t, _ := all["AddressType"].v.(string)
					if a, ok := parseAddr(s, t); ok {
						report(dev, a, sd, rssi)
					}
				}
			}
		case m := <-sig:
			dev, p := deviceSignal(m, ns)
			if dev == "" {
				continue
			}
			sd, ok := p["ServiceData"]
			_, rssiOnly := p["RSSI"]
			if !ok && !rssiOnly {
				continue
			}
			a, known := addrs[dev]
			if !ok || !known {
				// Read the device once in a while: its address, and its service data when the signal had only
				// the signal strength.
				if time.Since(asked[dev]) < 2*time.Second || len(asked) > 512 {
					continue
				}
				asked[dev] = time.Now()
				c, cancel := context.WithTimeout(ctx, 2*time.Second)
				r, err := b.call(c, bluez, dev, ifProps, "GetAll", "s", ifDevice)
				cancel()
				if err != nil || len(r.body) != 1 {
					continue
				}
				all := props(r.body[0])
				if !ok {
					if sd, ok = all["ServiceData"]; !ok {
						continue
					}
				}
				if rssi, ok := all["RSSI"]; ok {
					p["RSSI"] = rssi
				}
				s, _ := all["Address"].v.(string)
				t, _ := all["AddressType"].v.(string)
				var okA bool
				if a, okA = parseAddr(s, t); !okA {
					continue
				}
				addrs[dev] = a
			}
			report(dev, a, sd, p["RSSI"])
		}
	}
}

// noRSSI stands for a signal strength the service did not send: weaker than any heard (S-6).
const noRSSI int16 = -127

// rssiOf reads a signal strength; a missing or odd one reads as noRSSI, so that it never goes first.
func rssiOf(v variant) int16 {
	if r, ok := v.v.(int16); ok {
		return r
	}
	return noRSSI
}

// deviceSignal reads a signal about a device under the adapter ns: its path and the properties it names.
func deviceSignal(m *message, ns string) (objPath, map[string]variant) {
	switch {
	case m.member == "InterfacesAdded" && len(m.body) == 2:
		path, _ := m.body[0].(objPath)
		if !strings.HasPrefix(string(path), ns+"/") {
			return "", nil
		}
		ifs, _ := m.body[1].(dict)
		for _, i := range ifs {
			if i[0] == ifDevice {
				return path, props(i[1])
			}
		}
	case m.member == "PropertiesChanged" && len(m.body) >= 2:
		if s, _ := m.body[0].(string); s != ifDevice || !strings.HasPrefix(string(m.path), ns+"/") {
			return "", nil
		}
		return m.path, props(m.body[1])
	}
	return "", nil
}

// parseAddr reads "AA:BB:..." (as the service writes it) and its type.
func parseAddr(s, typ string) (Addr, bool) {
	var a Addr
	parts := strings.Split(s, ":")
	if len(parts) != 6 {
		return a, false
	}
	for i, p := range parts {
		if len(p) != 2 {
			return a, false
		}
		var v byte
		for _, c := range []byte(p) {
			switch {
			case c >= '0' && c <= '9':
				v = v<<4 | (c - '0')
			case c >= 'A' && c <= 'F':
				v = v<<4 | (c - 'A' + 10)
			case c >= 'a' && c <= 'f':
				v = v<<4 | (c - 'a' + 10)
			default:
				return a, false
			}
		}
		a.B[i] = v
	}
	a.Random = typ == "random"
	return a, true
}

func (z *BlueZ) Listen() (net.Listener, error) { return listenL2(PSM) }

func (z *BlueZ) Dial(ctx context.Context, a Addr) (net.Conn, error) { return dialL2(ctx, a, PSM) }
