package utils

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestApplyKeybindings(t *testing.T) {
	t.Cleanup(func() {
		if err := ApplyKeybindings(nil); err != nil {
			t.Fatal(err)
		}
	})

	err := ApplyKeybindings(map[string]string{
		"exit": "f10", "help": "CTRL+C", "system": "F3", "pods": "f2",
		"next_screen": "J", "move_down": "ö", "command_menu": "l", "sort_menu": "c",
		"previous_screen": "b", "move_up": "a",
	})
	if err != nil {
		t.Fatal(err)
	}
	if AppExitKey.Key != tcell.KeyF10 || HelpScreenKey.Key != tcell.KeyCtrlC ||
		SystemScreenKey.Key != tcell.KeyF3 || PodsScreenKey.Key != tcell.KeyF2 || SecretsScreenKey.Key != tcell.KeyF8 {
		t.Fatal("incorrect screen or exit keys")
	}
	labels := map[string]string{}
	for _, key := range UIKeysBindings {
		labels[key.KeyDesc] = key.Label()
	}
	if labels["exit application"] != "F10" || labels["display help screen"] != "Ctrl+c" {
		t.Fatalf("stale help labels: %v", labels)
	}

	plain := func(r rune) *tcell.EventKey { return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone) }
	if ParseKeyEventKey(plain('ö')).Key() != tcell.KeyDown || !NextScreenKey.MatchesLetter(plain('j')) {
		t.Fatal("custom movement failed")
	}
	if !PreviousScreenKey.MatchesLetter(ParseKeyEventKey(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone))) {
		t.Fatal("left arrow did not follow the previous-screen shortcut")
	}
	if !UnboundNavigationKey(plain('k')) || UnboundNavigationKey(plain('l')) || !CommandMenuKey.MatchesLetter(plain('l')) {
		t.Fatal("incorrect handling of former navigation keys")
	}
	ctrlC := tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModCtrl)
	ctrlA := tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModCtrl)
	if SortMenuKey.MatchesLetter(ctrlC) || ParseKeyEventKey(ctrlA) != ctrlA {
		t.Fatal("Ctrl shortcut interpreted as a plain letter")
	}

	if err := ApplyKeybindings(nil); err != nil || AppExitKey.Key != tcell.KeyCtrlC || MoveDownKey.Rune() != 'j' {
		t.Fatalf("failed to restore defaults: %v", err)
	}
}

func TestInvalidKeybindings(t *testing.T) {
	for _, keys := range []map[string]string{
		{"exit": "F1"}, {"exit": "Ctrl+I"}, {"exit": "Ctrl+X"}, {"help": "ctrl+p"},
		{"exit": "F13"}, {"help": "a"}, {"command_menu": "mm"}, {"move_up": "1"},
		{"help": "f9", "system": "F9"}, {"move_down": "M"}, {"unknown": "F10"},
		{"exit": "F12", "sort_menu": ""},
	} {
		if err := ApplyKeybindings(keys); err == nil {
			t.Errorf("accepted %v", keys)
		}
		if AppExitKey.Key != tcell.KeyCtrlC || HelpScreenKey.Key != tcell.KeyF1 {
			t.Fatal("invalid configuration changed defaults")
		}
	}
}
