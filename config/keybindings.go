package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var errUnknownSetting = errors.New("unknown setting")

// Keybindings reads optional overrides from the user's podman-tui configuration.
func Keybindings() (map[string]string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return readKeybindings(filepath.Join(dir, "podman-tui", "config.toml"))
}

func readKeybindings(path string) (map[string]string, error) {
	var cfg struct {
		Keys map[string]string `toml:"keybindings"`
	}

	meta, err := toml.DecodeFile(path, &cfg)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return nil, fmt.Errorf("%s: %w %q", path, errUnknownSetting, unknown[0])
	}

	return cfg.Keys, nil
}
