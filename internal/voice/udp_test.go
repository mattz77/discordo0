package voice

import (
	"context"
	"testing"

	disgoVoice "github.com/disgoorg/disgo/voice"
	"github.com/disgoorg/snowflake/v2"
)

// Closing a connection that is still connecting must not panic.
func TestCloseBeforeUDPOpen(t *testing.T) {
	noop := func(context.Context, snowflake.ID, *snowflake.ID, bool, bool) error { return nil }
	conn := disgoVoice.NewManager(noop, 1, managerOpts()...).CreateConn(2)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn.Close(ctx)
}
