## podman-tui

![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)
![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/containers/podman-tui)
![Go](https://github.com/containers/podman-tui/workflows/Go/badge.svg)
[![codecov](https://codecov.io/gh/navidys/podman-tui/branch/main/graph/badge.svg)](https://codecov.io/gh/navidys/podman-tui)

Terminal user interface for Podman environment.

![Screenshot](./podman-tui.gif)

- [**Overview**](#overview)
- [**Compatibility Matrix**](#compatibility-matrix)
- [**Installation**](#installation)
- [**PreRun Checks**](#prerun-checks)
- [**Key Bindings**](#key-bindings)
- [**Color Themes**](#color-themes)
- [**Code of Conduct**](#code-of-conduct)
- [**License**](#license)

## Overview

podman-tui is a terminal user interface for podman environment.
It is using [podman go bindings](https://github.com/podman-container-tools/podman/blob/v6.0.0/pkg/bindings/README.md) to communicate with local or remote podman machine (through SSH).

## Compatibility matrix

| Terminal User Interface  | Podman |
| ----------- | ------ |
| release-2.x | v6.x.y |
| release-1.x | v5.x.y |
| release-0.x | v4.x.y |

## Installation

Building from source (Linux, Windows and MacOS) or installing packaged versions are detailed in [install guide](install.md).

## PreRun Checks

* `podman.socket` service needs to be running on podman machine.
    The recommended way to start Podman system service in production mode is via systemd socket-activation:

    ```shell
    $ systemctl --user start podman.socket
    ```

    For non-systemd distributions, the socket can be created using the below command.
    Add this command to your distro or window manager’s autostart to start the service automatically.

    ```shell
    $ podman system service --time=0
    ```

    Note: This command creates the socket only for the user who runs it.

    See [start podman system service](https://podman.io/blogs/2020/08/10/podman-go-bindings.html) for more details.

* If the SSH key has a passphrase, then you need to set and export `CONTAINER_PASSPHRASE=<password>` variable.
    ```shell
    $ export CONTAINER_PASSPHRASE=keypass
    ```

* podman-tui uses 256 colors terminal mode on `Nix` system and standard ANSI colors on `Windows` system (use "command prompt" application).


## Key Bindings

The following shortcuts are the defaults.

| Action                           | Key        |
| -------------------------------- | ---------- |
| Display command menu             | m          |
| Display sort menu                | s          |
| Switch to next screen            | l          |
| Switch to previous screen        | h          |
| Move up                          | k          |
| Move down                        | j          |
| Exit application                 | Ctrl+c     |
| Close the active dialog          | Esc        |
| Switch between interface widgets | Tab        |
| Delete selected item             | Delete     |
| Move up/down                     | Up/Down    |
| Previous/Next screen             | Left/Right |
| Scroll Up                        | Page Up    |
| Scroll Down                      | Page Down  |
| Display help screen              | F1         |
| Display system screen            | F2         |
| Display pods screen              | F3         |
| Display containers screen        | F4         |
| Display volumes screen           | F5         |
| Display images screen            | F6         |
| Display networks screen          | F7         |
| Display secrets screen           | F8         |

### Custom shortcuts

Create `podman-tui/config.toml` in your user configuration directory and restart
podman-tui:
  * On Linux the path is `$XDG_CONFIG_HOME/podman-tui/config.toml` or
  `~/.config/podman-tui/config.toml` when `XDG_CONFIG_HOME` is unset.
  * On macOS use
  `~/Library/Application Support/podman-tui/config.toml`.
  * On Windows use
  `%AppData%\podman-tui\config.toml`.

Include only the shortcuts you want to change. For example, to exit with F10
and swap the Containers and Pods screens, use the following settings.

```toml
[keybindings]
exit = "F10"
containers = "F3"
pods = "F4"
```

The complete set of configurable defaults is shown below.

```toml
[keybindings]
exit = "Ctrl+C"
help = "F1"
system = "F2"
pods = "F3"
containers = "F4"
volumes = "F5"
images = "F6"
networks = "F7"
secrets = "F8"

command_menu = "m"
sort_menu = "s"
previous_screen = "h"
next_screen = "l"
move_up = "k"
move_down = "j"
```

- Exit and screen shortcuts accept F1 through F12. Exit also accepts Ctrl
  combined with C, G, N, O, R or T. Exit works even in dialogs.
- Screen shortcuts also accept Ctrl+A through Ctrl+Z except H, I, J, M, P,
  Q, S and Z. These combinations can conflict with terminal controls,
  special keys or the detach sequence.
- Menu and navigation shortcuts accept one letter. Values are case-insensitive
  in the file. Use the lowercase letter when navigating.
- Esc, Tab, Delete, arrow keys and Page Up/Down remain fixed.
- Each shortcut must be unique, including defaults you keep. Invalid settings
  stop startup with an error. The help screen and menu show the active bindings.

## Color Themes

podman-tui uses its own colors by default. To use your terminal's colors
instead, run it with `--theme terminal` or set `PODMAN_TUI_THEME=terminal`.
podman-tui then follows your terminal's color scheme, light or dark, even if
you change it while podman-tui is running. See the
[color theme guide](theme.md) for details and screenshots.

## Code of Conduct

This project is using the [Containers Community Code of Conduct](https://github.com/podman-container-tools/container-libs/blob/main/CODE-OF-CONDUCT.md)

## License

Licensed under the [Apache 2.0](LICENSE) license.
