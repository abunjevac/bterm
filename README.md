# bterm

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](go.mod)
[![Platform](https://img.shields.io/badge/platform-Linux-lightgrey?logo=linux&logoColor=white)](https://github.com/abunjevac/bterm)
[![Release](https://img.shields.io/github/v/release/abunjevac/bterm)](https://github.com/abunjevac/bterm/releases)
[![Build](https://github.com/abunjevac/bterm/actions/workflows/build.yml/badge.svg)](https://github.com/abunjevac/bterm/actions/workflows/build.yml)

An opinionated GTK4 terminal emulator with tabs and pane splitting. Powered by Go, GTK4, and libvte.

---

## Features

- **Tabs** — multiple terminals with numbered labels in the title bar
- **Pane splitting** — split any pane horizontally or vertically, infinitely nestable
- **Keyboard-first navigation** — focus and resize panes without the mouse
- **Font zoom** — adjust font size in the focused pane at runtime
- **CWD inheritance** — new tabs and splits open in the working directory of the active pane
- **Clipboard toasts** — brief overlay confirms copy and paste actions
- **Theme system** — TOML palette files; ships with an ayu default and multiple built-in palettes
- **Configurable applications** — open the focused terminal directory in an editor or file browser
- **Configurable keybindings** — remap any action in `~/.config/bterm/keymap.toml`

---

## Requirements

- Linux
- GTK4 (`libgtk-4-dev`)
- VTE GTK4 (`libvte-2.91-gtk4-dev`)
- Go 1.27+
- [Task](https://taskfile.dev) (optional, for `task` commands)

Install system dependencies on Ubuntu/Debian:

```bash
sudo apt install libgtk-4-dev libvte-2.91-gtk4-dev
```

---

## Installation

### Download a release

Grab the latest Linux binary from the [Releases](../../releases) page and put it on your `$PATH`:

```bash
chmod +x bterm
sudo mv bterm /usr/local/bin/
```

### Build from source

```bash
git clone https://github.com/abunjevac/bterm.git
cd bterm
task build          # requires Task — https://taskfile.dev
# or: go build -o bterm ./cmd/bterm
```

The generated GTK icon resource is committed. After changing an icon SVG or `internal/assets/icons.gresource.xml`, install
`glib-compile-resources` (`libglib2.0-bin` on Ubuntu/Debian) and regenerate it explicitly:

```bash
task generate-icons
```

### Desktop launcher and icon

Linux desktop shells resolve application icons through desktop integration metadata, not directly from a running GTK4
binary. The application window advertises the icon name `io.github.abunjevac.bterm`, while the desktop shell looks up
that name in the icon theme and associates the window with a `.desktop` entry. Without those files, the shell may show a
generic icon even though bterm has its own embedded artwork used in the About dialog.

Install the user-local desktop launcher and icon after installing or building the binary:

```bash
task install-desktop
```

This installs:

| File | Destination |
|------|-------------|
| Desktop entry | `~/.local/share/applications/io.github.abunjevac.bterm.desktop` |
| 512px icon | `~/.local/share/icons/hicolor/512x512/apps/io.github.abunjevac.bterm.png` |

The task also refreshes the desktop application database and icon cache. Close and relaunch bterm after installation so
the desktop shell can associate the new window with the launcher entry.

To remove the desktop integration files and refresh the caches:

```bash
task uninstall-desktop
```

---

## Command-line options

| Option                      | Purpose                                                        |
|-----------------------------|----------------------------------------------------------------|
| `-w`, `--working-directory` | Start in this directory                                        |
| `-c`, `--config`            | Use another config directory                                   |
| `-e COMMAND [ARGS...]`      | Run a command instead of the shell; must be the last option    |

```bash
bterm -w ~/src -e htop
bterm -e ssh -t nas 'cd /srv && exec "$SHELL" -l'
```

Everything after `-e` belongs to the command, so its own flags are passed through untouched. The pane closes when
the command exits.

---

## Configuration

bterm writes its configuration to `~/.config/bterm/` on first launch.

| File          | Purpose                             |
|---------------|-------------------------------------|
| `config.toml` | Font, theme, window size, shell     |
| `keymap.toml` | Key bindings                        |
| `themes/`     | Custom TOML palette files           |

Open `config.toml` from within bterm via **Open Config** in the hamburger menu or `Ctrl+,`.

### config.toml

```toml
font           = "Monospace"
font_size      = 12.0
theme          = "ayu"
shell          = ""          # defaults to $SHELL
shell_args     = ["-l"]
scrollback     = 10000
window_columns = 180
window_rows    = 40
title          = "bterm"
terminal_notification_method = "dbus"  # "dbus" or "off"
editor          = "zed"
editor_args     = ["{cwd}"]
file_browser    = "dolphin"
file_browser_args = ["{cwd}"]
legacy_programs = []  # e.g. ["telnet"]
commands        = []  # e.g. ["ls -la", "git status"]
```

`{cwd}` is replaced with the focused terminal's current directory. Configure the executable and arguments in Preferences; the terminal popup menu also provides **Open > Editor** and **Open > File Browser**.

`legacy_programs` lists foreground program names (the kernel `comm` name, at most 15 characters) for which bterm sends `^H` for Backspace, `DEL` for Delete, `ESC[1~` for Home and `ESC[4~` for End instead of the xterm defaults (`DEL`, `ESC[3~`, `ESC[H` and `ESC[F`). Use it for old telnet-style programs that expect this convention. Only unmodified keys are affected, and the check happens on each key press.

`commands` holds up to four shell commands, bound by default to `Super+F1`–`Super+F4`. The command is typed into the focused terminal followed by a newline; unset slots do nothing. Edit them under **Commands** in Preferences.

Terminal notifications are enabled by default. bterm listens for sequences such as `OSC 777;notify;Title;Message ST` and `OSC 9;Message ST`, then sends them directly to `org.freedesktop.Notifications` over D-Bus.

Trigger a notification from the shell:

```bash
# OSC 777 — title and message
printf '\033]777;notify;Build complete;All tests passed\a'

# OSC 9 — message only
printf '\033]9;Build complete\a'
```

bterm also detects `OSC 52` clipboard writes and shows a "Copied" toast:

```bash
# Copy "Hello" to the system clipboard
printf '\033]52;c;SGVsbG8=\a'
```

### Kitty keyboard protocol

bterm implements the kitty keyboard protocol disambiguate mode, which allows terminal applications like Neovim to distinguish key combinations that legacy encoding cannot (e.g. `Ctrl+Shift+A` vs `Ctrl+A`, `Ctrl+Enter` vs `Enter`). The protocol is negotiated at runtime by the application — no configuration needed.

---

## Keyboard shortcuts

All bindings are configurable in `~/.config/bterm/keymap.toml`. The current set is also visible in the app via
**Keyboard Shortcuts** in the hamburger menu.

### Tabs

| Shortcut           | Action                |
|--------------------|-----------------------|
| `Ctrl+Shift+T`     | New tab at end        |
| `Ctrl+Shift+R`     | New tab after current |
| `Ctrl+Shift+Q`     | Close tab             |
| `Alt+1` – `Alt+9`  | Switch to tab N       |

### Panes

| Shortcut                  | Action                |
|---------------------------|-----------------------|
| `Ctrl+Shift+O`            | Split pane left/right |
| `Ctrl+Shift+E`            | Split pane top/bottom |
| `Ctrl+Shift+W`            | Close focused pane    |
| `Alt+←/→/↑/↓`            | Move focus to pane    |
| `Ctrl+Shift+←/→/↑/↓`     | Resize focused pane   |

### Clipboard

| Shortcut                         | Action |
|----------------------------------|--------|
| `Ctrl+Shift+C`                   | Copy   |
| `Ctrl+Insert`                    | Copy; with no selection, sends Ctrl+C to programs using the kitty keyboard protocol (e.g. Claude Code copies its own selection) |
| `Ctrl+Shift+V` / `Shift+Insert`  | Paste  |

### Font

| Shortcut       | Action     |
|----------------|------------|
| `Ctrl+Numpad+` | Zoom in    |
| `Ctrl+Numpad−` | Zoom out   |
| `Ctrl+Numpad*` | Reset zoom |

### App

| Shortcut | Action      |
|----------|-------------|
| `Ctrl+,` | Open Config |
| `Ctrl+Shift+I` | Open editor in current directory |
| `Ctrl+Shift+F` | Open file browser in current directory |
| `Super+F1`–`Super+F4` | Send configured command 1–4 to the terminal and run it (no-op when unset) |

---

## Releasing

Prepare and push a release using a semantic version, with or without the `v` prefix:

```bash
task prepare-release VERSION=0.2.0
task push-release VERSION=0.2.0
```

The prepare task generates and commits `CHANGELOG.md`, then creates an annotated release tag. The push task atomically
pushes the current branch and release tag. Pushing the tag triggers the GitHub Actions workflow, which builds a Linux
binary, creates a GitHub release with auto-generated notes, and prunes releases beyond the three most recent.

---

## Development

```bash
task build    # build binary
task run      # build and run
task test     # run tests
task lint     # golangci-lint + go vet
task check    # lint + test + osv-scanner
task tidy     # go mod tidy
```

### Editor setup (clangd / Zed)

Editors that use clangd for the C sources (e.g. Zed) report `'vte/vte.h' file not found`, because clangd does not see the pkg-config include flags that cgo uses. Generate a compilation database once after cloning, and again after upgrading VTE or GTK:

```bash
task compile-commands
```

This writes `compile_commands.json` (requires `jq` and `libvte-2.91-gtk4-dev`). The file is machine-specific and gitignored; restart the editor's language server afterwards.

---

## License

[MIT](LICENSE) © Alan Bunjevac
