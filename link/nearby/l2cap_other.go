//go:build !linux

package nearby

import (
	"context"
	"net"
	"os"
)

func listenL2(uint16) (net.Listener, error)                  { return nil, ErrNoRadio }
func dialL2(context.Context, Addr, uint16) (net.Conn, error) { return nil, ErrNoRadio }

var _ = os.Getuid
