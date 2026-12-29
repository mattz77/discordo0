package voice

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	ariDiscord "github.com/diamondburned/arikawa/v3/discord"
	disgoVoice "github.com/disgoorg/disgo/voice"
	"github.com/disgoorg/snowflake/v2"
	"github.com/gordonklaus/portaudio"
)

func TestIsSilentHonorsVoiceActivity(t *testing.T) {
	vm := NewVoiceManager(nil, Config{
		VoiceActivity: true,
		NoiseGate:     0.5,
	})

	pcm := make([]int16, frameSize)
	if !vm.isSilent(pcm) {
		t.Fatal("expected silence when voice activity is enabled")
	}

	vm.voiceActivity = false
	if vm.isSilent(pcm) {
		t.Fatal("expected silence gating to be disabled when voice activity is off")
	}
}

func TestJoinSameConnectedChannelIsIdempotent(t *testing.T) {
	if !isSameConnectedVoiceChannel(VoiceConnected, ariDiscord.GuildID(1), ariDiscord.ChannelID(2), ariDiscord.GuildID(1), ariDiscord.ChannelID(2)) {
		t.Fatal("expected repeat join to same connected voice channel to be recognized")
	}
	if isSameConnectedVoiceChannel(VoiceConnecting, ariDiscord.GuildID(1), ariDiscord.ChannelID(2), ariDiscord.GuildID(1), ariDiscord.ChannelID(2)) {
		t.Fatal("connecting state must not be treated as an established connection")
	}
	if isSameConnectedVoiceChannel(VoiceConnected, ariDiscord.GuildID(1), ariDiscord.ChannelID(2), ariDiscord.GuildID(1), ariDiscord.ChannelID(3)) {
		t.Fatal("different target channel must not be treated as the same connection")
	}
}

func TestLeaveClosesVoiceConnectionBeforeRemovingIt(t *testing.T) {
	conn := &closeTrackingVoiceConn{}
	manager := &removeTrackingVoiceManager{conn: conn}
	vm := &VoiceManager{
		voiceMgr:  manager,
		conn:      conn,
		connState: VoiceConnected,
		guildID:   ariDiscord.GuildID(42),
		channelID: ariDiscord.ChannelID(43),
	}

	if err := vm.Leave(); err != nil {
		t.Fatalf("leave voice channel: %v", err)
	}
	if !conn.closed {
		t.Fatal("expected Leave to close the active voice connection")
	}
	if len(manager.removed) != 1 || manager.removed[0] != snowflake.ID(42) {
		t.Fatalf("expected guild connection removed after close, got %v", manager.removed)
	}
	if manager.removedBeforeClose[0] {
		t.Fatal("expected voice connection to be closed before manager removal")
	}
}

type closeTrackingVoiceConn struct {
	disgoVoice.Conn
	closed bool
}

func (conn *closeTrackingVoiceConn) Gateway() disgoVoice.Gateway {
	return fakeGateway{steps: new([]string)}
}

func (conn *closeTrackingVoiceConn) Close(context.Context) {
	conn.closed = true
}

type removeTrackingVoiceManager struct {
	disgoVoice.Manager
	conn               *closeTrackingVoiceConn
	removed            []snowflake.ID
	removedBeforeClose []bool
}

func (manager *removeTrackingVoiceManager) RemoveConn(guildID snowflake.ID) {
	manager.removed = append(manager.removed, guildID)
	manager.removedBeforeClose = append(manager.removedBeforeClose, !manager.conn.closed)
}

func TestFindDeviceByName(t *testing.T) {
	devices := []*portaudio.DeviceInfo{
		{Name: "Mic", MaxInputChannels: 1},
		{Name: "Speaker", MaxOutputChannels: 2},
	}

	device, err := findDeviceByName(devices, "Mic", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if device.Name != "Mic" {
		t.Fatalf("got device %q", device.Name)
	}

	if _, err := findDeviceByName(devices, "Mic", false); err == nil || !strings.Contains(err.Error(), "output device") {
		t.Fatalf("expected output capability error, got %v", err)
	}

	if _, err := findDeviceByName(devices, "Missing", true); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestMixerCleanupRemovesStaleDecoders(t *testing.T) {
	stale := time.Now().Add(-staleTimeout - time.Millisecond)
	fresh := time.Now()

	mixer := &Mixer{
		decoders: map[uint32]*decoderState{
			1: {decoder: &OpusDecoder{}, lastSeen: stale},
			2: {decoder: &OpusDecoder{}, lastSeen: fresh},
		},
	}

	mixer.Cleanup()

	if _, ok := mixer.decoders[1]; ok {
		t.Fatal("expected stale decoder to be removed")
	}
	if _, ok := mixer.decoders[2]; !ok {
		t.Fatal("expected fresh decoder to remain")
	}
}

func TestMarkSpeakingExpires(t *testing.T) {
	vm := NewVoiceManager(nil, Config{})

	var (
		mu     sync.Mutex
		events []bool
		done   = make(chan struct{})
	)

	vm.OnSpeakingChange(func(_ ariDiscord.UserID, speaking bool) {
		mu.Lock()
		events = append(events, speaking)
		if len(events) == 2 {
			select {
			case <-done:
			default:
				close(done)
			}
		}
		mu.Unlock()
	})

	vm.markSpeaking(ariDiscord.UserID(42))

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for speaking expiration")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	if !events[0] || events[1] {
		t.Fatalf("got events %v, want [true false]", events)
	}
}

func TestAbortJoinClosesConnectionBeforeRemovingIt(t *testing.T) {
	conn := &closeTrackingVoiceConn{}
	manager := &removeTrackingVoiceManager{conn: conn}
	vm := &VoiceManager{voiceMgr: manager, conn: conn, guildID: 42, connState: VoiceConnecting}

	vm.abortJoin(conn)

	if !conn.closed {
		t.Fatal("expected abortJoin to close the opened connection")
	}
	if len(manager.removed) != 1 || manager.removedBeforeClose[0] {
		t.Fatalf("expected removal after close, got %v", manager.removed)
	}
}
