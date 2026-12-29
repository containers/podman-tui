package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadKeybindings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if keys, err := readKeybindings(path); err != nil || len(keys) != 0 {
		t.Fatalf("missing file: %v, %v", keys, err)
	}

	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("[keybindings]\nexit = 'F10'")
	if keys, err := readKeybindings(path); err != nil || len(keys) != 1 || keys["exit"] != "F10" {
		t.Fatalf("partial config: %v, %v", keys, err)
	}

	for _, data := range []string{"[keybindings", "[keybindings]\nexit = 1", "[keybinds]\nexit = 'F9'"} {
		write(data)
		if _, err := readKeybindings(path); err == nil {
			t.Errorf("accepted invalid config %q", data)
		}
	}
}
