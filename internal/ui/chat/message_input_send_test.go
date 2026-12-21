package chat

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ayn2op/tview"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

type trackedReader struct {
	*strings.Reader
	closes int
}

func (r *trackedReader) Close() error { r.closes++; return nil }

func TestSendKeepsDraftOnFailureAndClosesFilesOnSuccess(t *testing.T) {
	view := NewView(tview.NewApplication(), testConfig(t), "")
	view.SetSelectedChannel(&discord.Channel{ID: 1, Type: discord.GuildText})
	input := view.messageInput
	reader := &trackedReader{Reader: strings.NewReader("data")}
	input.attach("fixture.txt", reader)
	input.SetText("hello", true)

	fail := true
	var uploaded []string
	input.sendMessage = func(_ discord.ChannelID, data api.SendMessageData) error {
		body, err := io.ReadAll(data.Files[0].Reader)
		if err != nil {
			return err
		}
		uploaded = append(uploaded, string(body))
		if fail {
			return errors.New("offline")
		}
		return nil
	}

	input.send()
	if input.GetText() != "hello" || len(input.sendMessageData.Files) != 1 || reader.closes != 0 {
		t.Fatalf("failed send lost the draft: text %q, files %d, closes %d",
			input.GetText(), len(input.sendMessageData.Files), reader.closes)
	}

	fail = false
	input.send()
	if len(uploaded) != 2 || uploaded[1] != "data" {
		t.Fatalf("retry uploads = %q, want the whole file twice", uploaded)
	}
	if input.GetText() != "" || len(input.sendMessageData.Files) != 0 || reader.closes != 1 {
		t.Fatalf("successful send left state: text %q, files %d, closes %d",
			input.GetText(), len(input.sendMessageData.Files), reader.closes)
	}
}
