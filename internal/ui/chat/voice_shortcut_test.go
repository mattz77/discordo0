package chat

import (
	"testing"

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
