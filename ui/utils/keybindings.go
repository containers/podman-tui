package utils

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

var (
	errDuplicateKey   = errors.New("duplicate shortcut")
	errUnknownAction  = errors.New("unknown action")
	errExpectedLetter = errors.New("expected a single letter")
	errReservedKey    = errors.New("reserved shortcut")
	errExpectedKey    = errors.New("expected F1-F12 or Ctrl+letter")
)

type binding struct {
	name       string
	target     *uiKeyInfo
	defaultKey uiKeyInfo
}

func newBinding(name string, key *uiKeyInfo) binding {
	return binding{name: name, target: key, defaultKey: *key}
}

var configurableKeys = []binding{
	newBinding("exit", &AppExitKey),
	newBinding("help", &HelpScreenKey),
	newBinding("system", &SystemScreenKey),
	newBinding("pods", &PodsScreenKey),
	newBinding("containers", &ContainersScreenKey),
	newBinding("volumes", &VolumesScreenKey),
	newBinding("images", &ImagesScreenKey),
	newBinding("networks", &NetworksScreenKey),
	newBinding("secrets", &SecretsScreenKey),
	newBinding("command_menu", &CommandMenuKey),
	newBinding("sort_menu", &SortMenuKey),
	newBinding("previous_screen", &PreviousScreenKey),
	newBinding("next_screen", &NextScreenKey),
	newBinding("move_up", &MoveUpKey),
	newBinding("move_down", &MoveDownKey),
}

// ApplyKeybindings validates the complete set before updating the UI at startup.
func ApplyKeybindings(overrides map[string]string) error {
	keys := make(map[string]uiKeyInfo)
	used := make(map[string]string)

	for _, action := range configurableKeys {
		key := action.defaultKey
		if value, ok := overrides[action.name]; ok {
			err := parseBinding(&key, value, action.target == &AppExitKey)
			if err != nil {
				return fmt.Errorf("%s = %q: %w", action.name, value, err)
			}
		}

		if previous, ok := used[key.KeyLabel]; ok {
			return fmt.Errorf("%w: %s and %s both use %s", errDuplicateKey, previous, action.name, key.KeyLabel)
		}

		used[key.KeyLabel] = action.name
		keys[action.name] = key
	}

	for name := range overrides {
		if _, ok := keys[name]; !ok {
			return fmt.Errorf("%w %q", errUnknownAction, name)
		}
	}

	for _, action := range configurableKeys {
		*action.target = keys[action.name]
	}

	return nil
}

func parseBinding(key *uiKeyInfo, value string, global bool) error {
	value = strings.ToLower(strings.TrimSpace(value))
	if key.KeyRune != 0 {
		letter, size := utf8.DecodeRuneInString(value)
		if size != len(value) || !unicode.IsLetter(letter) {
			return errExpectedLetter
		}

		key.KeyRune = letter
		key.KeyLabel = value

		return nil
	}

	for code := tcell.KeyF1; code <= tcell.KeyF12; code++ {
		if strings.EqualFold(value, tcell.KeyNames[code]) {
			key.Key = code
			key.KeyLabel = tcell.KeyNames[code]

			return nil
		}
	}

	return parseControlKey(key, value, global)
}

func parseControlKey(key *uiKeyInfo, value string, global bool) error {
	letter, ok := strings.CutPrefix(value, "ctrl+")
	if !ok || len(letter) != 1 || letter[0] < 'a' || letter[0] > 'z' {
		return errExpectedKey
	}

	// Avoid terminal aliases, flow control and the detach sequence. Exit
	// also runs inside dialogs, where editing shortcuts must stay available.
	const (
		terminalKeys = "hijmpqsz"
		editingKeys  = "abdefkluvwxy"
	)

	if strings.Contains(terminalKeys, letter) || (global && strings.Contains(editingKeys, letter)) {
		return errReservedKey
	}

	key.Key = tcell.KeyCtrlA + tcell.Key(letter[0]-'a')
	key.KeyLabel = "Ctrl+" + letter

	return nil
}

// UnboundNavigationKey reports whether a former shortcut would fall through
// to tview's built-in table navigation. Call after translating navigation keys.
func UnboundNavigationKey(event *tcell.EventKey) bool {
	return event.Key() == tcell.KeyRune && strings.ContainsRune("hjkl", event.Rune()) &&
		!CommandMenuKey.MatchesLetter(event) && !SortMenuKey.MatchesLetter(event)
}
