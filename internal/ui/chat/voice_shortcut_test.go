package chat

import (
	"testing"

	"github.com/ayn2op/tview/keybind"
	"github.com/gdamore/tcell/v3"
)

func TestGlobalMuteShortcutMatchesEitherLetterCase(t *testing.T) {
	binding := testConfig(t).Keybinds.Voice.GlobalToggleMute.Keybind
	for _, letter := range []string{"m", "M"} {
		event := tcell.NewEventKey(tcell.KeyRune, letter, tcell.ModCtrl|tcell.ModShift)
		if !matchesGlobal(event, binding) {
			t.Errorf("ctrl+shift+%s did not match", letter)
		}
	}
	if matchesGlobal(tcell.NewEventKey(tcell.KeyRune, "m", tcell.ModNone), binding) {
		t.Error("plain m must stay available for typing")
	}
}

func TestRestoredShortcutDefaults(t *testing.T) {
	keys := testConfig(t).Keybinds
	for name, check := range map[string]struct {
		event   *tcell.EventKey
		binding keybind.Keybind
	}{
		"f9 mutes":          {tcell.NewEventKey(tcell.KeyF9, "", tcell.ModNone), keys.Voice.GlobalToggleMute.Keybind},
		"yank y":            {tcell.NewEventKey(tcell.KeyRune, "y", tcell.ModNone), keys.MessagesList.YankContent.Keybind},
		"yank ctrl+shift+c": {tcell.NewEventKey(tcell.KeyRune, "C", tcell.ModCtrl|tcell.ModShift), keys.MessagesList.YankContent.Keybind},
		"input copy":        {tcell.NewEventKey(tcell.KeyRune, "C", tcell.ModCtrl|tcell.ModShift), keys.MessageInput.Copy.Keybind},
	} {
		if !matchesGlobal(check.event, check.binding) {
			t.Errorf("%s did not match", name)
		}
	}
}
