package voice

import (
	"fmt"

	disgoVoice "github.com/disgoorg/disgo/voice"
	"github.com/disgoorg/godave"
	"github.com/disgoorg/godave/golibdave"
)

// safeUDPConn guards Close: disgo v0.19.2 dereferences a nil socket when a
// connection is closed before its UDP side is open (leave, rejoin or gateway
// drop while still connecting), which took the whole app down.
type safeUDPConn struct{ disgoVoice.UDPConn }

func (c safeUDPConn) Close() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("closing voice UDP connection: %v", r)
		}
	}()
	return c.UDPConn.Close()
}

func newUDPConn(session godave.Session, ssrcLookup disgoVoice.SsrcLookupFunc, opts ...disgoVoice.UDPConnConfigOpt) disgoVoice.UDPConn {
	return safeUDPConn{disgoVoice.NewUDPConn(session, ssrcLookup, opts...)}
}

func managerOpts() []disgoVoice.ManagerConfigOpt {
	return []disgoVoice.ManagerConfigOpt{
		disgoVoice.WithDaveSessionCreateFunc(golibdave.NewSession),
		disgoVoice.WithConnConfigOpts(disgoVoice.WithUDPConnCreateFunc(newUDPConn)),
	}
}
