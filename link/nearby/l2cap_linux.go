//go:build linux

package nearby

// Channel sockets of the kernel (AF_BLUETOOTH, L2CAP, low energy with credit flow), non-blocking and in Go's
// poller through os.NewFile: reads and writes wait with deadlines and resume after a signal (no EINTR).

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	afBluetooth   = 31
	btprotoL2CAP  = 0
	solBluetooth  = 274
	btSndMTU      = 12
	btRcvMTU      = 13
	bdaddrLEPub   = 1
	bdaddrLERand  = 2
	rcvMTU        = 1024
	sockaddrL2Len = 14
)

// sockaddrL2 as the kernel reads it: family, psm (little endian), address (reversed), cid, address type.
func sockaddrL2(psm uint16, a Addr) [sockaddrL2Len]byte {
	var s [sockaddrL2Len]byte
	binary.LittleEndian.PutUint16(s[0:], afBluetooth)
	binary.LittleEndian.PutUint16(s[2:], psm)
	for i := range 6 {
		s[4+i] = a.B[5-i]
	}
	s[12] = bdaddrLEPub
	if a.Random {
		s[12] = bdaddrLERand
	}
	return s
}

func addrOf(s []byte) Addr {
	var a Addr
	for i := range 6 {
		a.B[i] = s[4+5-i]
	}
	a.Random = s[12] == bdaddrLERand
	return a
}

func rawSock() (int, error) {
	fd, err := syscall.Socket(afBluetooth, syscall.SOCK_SEQPACKET|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, btprotoL2CAP)
	if err != nil {
		if err == syscall.EAFNOSUPPORT || err == syscall.EPROTONOSUPPORT {
			return -1, ErrNoRadio
		}
		return -1, err
	}
	return fd, nil
}

func bind(fd int, psm uint16) error {
	sa := sockaddrL2(psm, Addr{})
	if _, _, e := syscall.Syscall(syscall.SYS_BIND, uintptr(fd), uintptr(unsafe.Pointer(&sa[0])), sockaddrL2Len); e != 0 {
		return e
	}
	// The receive size, after bind: before it the kernel does not know the channel is low energy (EINVAL).
	mtu := uint16(rcvMTU)
	syscall.Syscall6(syscall.SYS_SETSOCKOPT, uintptr(fd), solBluetooth, btRcvMTU, uintptr(unsafe.Pointer(&mtu)), 2, 0)
	return nil
}

func sockU16(fd, opt int) int {
	var v uint16
	n := uint32(2)
	if _, _, e := syscall.Syscall6(syscall.SYS_GETSOCKOPT, uintptr(fd), solBluetooth, uintptr(opt), uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&n)), 0); e != 0 {
		return 0
	}
	return int(v)
}

func peerName(fd int) (Addr, error) {
	var s [32]byte
	n := uint32(len(s))
	if _, _, e := syscall.Syscall(syscall.SYS_GETPEERNAME, uintptr(fd), uintptr(unsafe.Pointer(&s[0])), uintptr(unsafe.Pointer(&n))); e != 0 {
		return Addr{}, e
	}
	if n < sockaddrL2Len {
		return Addr{}, errors.New("short peer address")
	}
	return addrOf(s[:]), nil
}

// l2conn is one channel. Writes go out in pieces of at most the other end's receive size (a packet each);
// reads give a stream (a packet larger than the caller's buffer waits in rest).
type l2conn struct {
	f          *os.File
	self       Addr
	remote     Addr
	sndMTU     int
	rmu        sync.Mutex
	buf        []byte
	rest       []byte
	wmu        sync.Mutex
	closeOnce  sync.Once
	closeError error
}

func newL2conn(f *os.File, fd int, remote Addr) *l2conn {
	snd := sockU16(fd, btSndMTU)
	if snd < 23 {
		snd = 23
	}
	rcv := sockU16(fd, btRcvMTU)
	if rcv < rcvMTU {
		rcv = rcvMTU
	}
	return &l2conn{f: f, remote: remote, sndMTU: snd, buf: make([]byte, rcv+64)}
}

func (c *l2conn) Read(p []byte) (int, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()
	if len(c.rest) == 0 {
		n, err := c.f.Read(c.buf)
		if err != nil {
			return 0, err
		}
		c.rest = c.buf[:n]
	}
	n := copy(p, c.rest)
	c.rest = c.rest[n:]
	return n, nil
}

func (c *l2conn) Write(p []byte) (int, error) {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	done := 0
	for done < len(p) {
		end := min(len(p), done+c.sndMTU)
		n, err := c.f.Write(p[done:end])
		done += n
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

func (c *l2conn) Close() error {
	c.closeOnce.Do(func() { c.closeError = c.f.Close() })
	return c.closeError
}

func (c *l2conn) LocalAddr() net.Addr                { return c.self }
func (c *l2conn) RemoteAddr() net.Addr               { return c.remote }
func (c *l2conn) SetDeadline(t time.Time) error      { return c.f.SetDeadline(t) }
func (c *l2conn) SetReadDeadline(t time.Time) error  { return c.f.SetReadDeadline(t) }
func (c *l2conn) SetWriteDeadline(t time.Time) error { return c.f.SetWriteDeadline(t) }

// l2listener accepts channels on PSM.
type l2listener struct {
	f *os.File
}

func listenL2(psm uint16) (net.Listener, error) {
	fd, err := rawSock()
	if err != nil {
		return nil, err
	}
	if err := bind(fd, psm); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	if err := syscall.Listen(fd, 2); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	return &l2listener{f: os.NewFile(uintptr(fd), "l2cap-listen")}, nil
}

func (l *l2listener) Accept() (net.Conn, error) {
	rc, err := l.f.SyscallConn()
	if err != nil {
		return nil, err
	}
	nfd := -1
	var aerr error
	err = rc.Read(func(fd uintptr) bool {
		// A raw accept4: the one of package syscall closes a socket whose address family it does not know.
		r, _, e := syscall.Syscall6(syscall.SYS_ACCEPT4, fd, 0, 0, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, 0, 0)
		switch e {
		case 0:
			nfd = int(r)
		case syscall.EAGAIN:
			return false
		case syscall.EINTR, syscall.ECONNABORTED:
			return false
		default:
			aerr = e
		}
		return true
	})
	if err != nil {
		return nil, err
	}
	if aerr != nil {
		return nil, aerr
	}
	remote, _ := peerName(nfd)
	return newL2conn(os.NewFile(uintptr(nfd), "l2cap"), nfd, remote), nil
}

func (l *l2listener) Close() error   { return l.f.Close() }
func (l *l2listener) Addr() net.Addr { return Addr{} }

func dialL2(ctx context.Context, a Addr, psm uint16) (net.Conn, error) {
	fd, err := rawSock()
	if err != nil {
		return nil, err
	}
	if err := bind(fd, 0); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	sa := sockaddrL2(psm, a)
	_, _, e := syscall.Syscall(syscall.SYS_CONNECT, uintptr(fd), uintptr(unsafe.Pointer(&sa[0])), sockaddrL2Len)
	if e != 0 && e != syscall.EINPROGRESS && e != syscall.EAGAIN && e != syscall.EINTR {
		syscall.Close(fd)
		return nil, e
	}
	f := os.NewFile(uintptr(fd), "l2cap-dial")
	if dl, ok := ctx.Deadline(); ok {
		f.SetWriteDeadline(dl)
	}
	stop := context.AfterFunc(ctx, func() { f.SetWriteDeadline(time.Unix(1, 0)) })
	defer stop()
	rc, err := f.SyscallConn()
	if err != nil {
		f.Close()
		return nil, err
	}
	var cerr error
	werr := rc.Write(func(fd uintptr) bool {
		v, err := syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_ERROR)
		if err != nil {
			cerr = err
			return true
		}
		if v != 0 {
			cerr = syscall.Errno(v)
			return true
		}
		// The kernel gives the peer's name already while it connects: only a writable socket is connected.
		ready, err := writable(int(fd))
		if err != nil {
			cerr = err
			return true
		}
		return ready
	})
	if werr == nil {
		werr = cerr
	}
	if werr != nil {
		f.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, werr
	}
	f.SetWriteDeadline(time.Time{})
	return newL2conn(f, fd, a), nil
}

// writable polls fd once without waiting: whether a write would not block (a connected channel), or the
// socket's error.
func writable(fd int) (bool, error) {
	type pollFd struct {
		fd      int32
		events  int16
		revents int16
	}
	const pollOut, pollErr, pollHup = 0x4, 0x8, 0x10
	p := pollFd{fd: int32(fd), events: pollOut}
	var ts syscall.Timespec
	for {
		n, _, e := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(&p)), 1, uintptr(unsafe.Pointer(&ts)), 0, 0, 0)
		if e == syscall.EINTR {
			continue
		}
		if e != 0 {
			return false, e
		}
		if n == 0 {
			return false, nil
		}
		break
	}
	if p.revents&(pollErr|pollHup) != 0 {
		v, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ERROR)
		if err != nil {
			return false, err
		}
		if v != 0 {
			return false, syscall.Errno(v)
		}
		return false, syscall.ECONNREFUSED
	}
	return p.revents&pollOut != 0, nil
}
