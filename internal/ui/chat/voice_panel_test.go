package chat

import (
	"strings"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
)

func TestVoicePanelRendersParticipantSummary(t *testing.T) {
	vp := newVoicePanel(testConfig(t), &View{})
	vp.setChannelName("Lobby")
	vp.addParticipant(discord.UserID(1), "Alice")
	vp.addParticipant(discord.UserID(2), "Bob")

	vp.render()
	if text := vp.GetText(); !strings.Contains(text, "Participants: 2") {
		t.Fatalf("expected participant count in voice panel, got %q", text)
	}
	if !strings.Contains(vp.GetText(), "Alice") || !strings.Contains(vp.GetText(), "Bob") {
		t.Fatalf("expected participant names in voice panel, got %q", vp.GetText())
	}
}

func TestVoicePanelRendersNoParticipantsMessage(t *testing.T) {
	vp := newVoicePanel(testConfig(t), &View{})
	vp.setChannelName("Lobby")

	vp.render()
	if text := vp.GetText(); !strings.Contains(text, "No participants") {
		t.Fatalf("expected empty participant message in voice panel, got %q", text)
	}
}
