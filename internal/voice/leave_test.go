package voice

import (
	"context"
	"slices"
	"testing"

	disgoVoice "github.com/disgoorg/disgo/voice"
)

type fakeGateway struct {
	disgoVoice.Gateway
	steps *[]string
}

func (g fakeGateway) Close() { *g.steps = append(*g.steps, "gateway closed") }

type fakeConn struct {
	disgoVoice.Conn
	steps *[]string
}

func (c fakeConn) Gateway() disgoVoice.Gateway { return fakeGateway{steps: c.steps} }
func (c fakeConn) Close(context.Context)       { *c.steps = append(*c.steps, "disconnect") }

// Fechar o websocket de voz antes de avisar o Discord impede a reconexão sem fim,
// e os handlers precisam continuar ligados para a confirmação de saída chegar.
func TestLeaveOrder(t *testing.T) {
	var steps []string
	vm := NewVoiceManager(nil, Config{})
	vm.voiceMgr = disgoVoice.NewManager(nil, 1, managerOpts()...)
	vm.connState = VoiceConnected
	vm.conn = fakeConn{steps: &steps}
	vm.detachHandlers = []func(){func() { steps = append(steps, "detach") }}

	if err := vm.Leave(); err != nil {
		t.Fatal(err)
	}

	want := []string{"gateway closed", "disconnect", "detach"}
	if !slices.Equal(steps, want) {
		t.Fatalf("steps = %q, want %q", steps, want)
	}
}
