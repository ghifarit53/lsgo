# lsgo

A tiny `ls` replacement written in Go that shows a [Nerd Font](https://www.nerdfonts.com/) icon and color for every entry.

<img src="docs/screenshot.png" alt="lsgo screenshot" width="320">

## Requirements

- Go 1.25+
- A terminal using a Nerd Font, otherwise icons render as empty boxes

## Install

```sh
go install github.com/ghifarit53/lsgo@latest
```

Or build from source:

```sh
git clone https://github.com/ghifarit53/lsgo
cd lsgo
go build -o lsgo .
```

## Usage

```
lsgo [-a] [-t] [-L depth] [path]
```

| Argument | Description                                              |
| -------- | -------------------------------------------------------- |
| `path`   | Directory to list (default `.`). A file shows one entry. |
| `-a`     | Include hidden files (names starting with `.`)           |
| `-t`     | Show a tree of nested directories                        |
| `-L n`   | Max tree depth (default `2`); implies `-t`               |

```sh
lsgo              # current directory
lsgo -a ~/code    # another directory, including hidden files
lsgo main.go      # a single file
lsgo -t           # tree: current directory plus one level inside
lsgo -L 4 src     # tree of src, 4 levels deep
```

Flags must come before the path.

### Tree depth

Depth counts the listed directory itself: `-L 1` is a plain listing, `-L 2` (the default) also shows the contents of each subdirectory, and so on. Symlinked directories are shown but never followed, so link loops can't happen.

Directories are listed first, then files, each group sorted alphabetically (case-insensitive).

### Colors

Colors are used only when stdout is a terminal, so `lsgo | grep foo` prints plain text.

| Variable            | Effect                               |
| ------------------- | ------------------------------------ |
| `NO_COLOR`          | Disable colors (any non-empty value)                      |
| `CLICOLOR_FORCE=1`  | Force colors even when not a TTY     |

## Icons

Icons are picked in this order:

1. Entry kind: directory (empty / symlink variants), broken symlink, symlink, executable, empty file. Directories with a known extension, such as macOS `.app` bundles, get their own icon from `dir_extensions`
2. Exact file name, e.g. `Makefile`, `Dockerfile`, `go.mod`, `.gitignore`
3. File extension (case-insensitive), e.g. `.go`, `.PNG`
4. Content sniffing: unknown files that look like text get a text icon. Online-only cloud files (iCloud Drive and the like, macOS) are never read, so they are not downloaded
5. A generic file icon

## Configuration

All icons and colors live in [`config.default.yaml`](config.default.yaml), which is embedded in the binary. To add or change an icon without rebuilding, create your own file; it is merged on top of the defaults, so you only list what you want to change.

Location, first match wins:

1. `$LSGO_CONFIG`
2. `$XDG_CONFIG_HOME/lsgo/config.yaml`
3. `~/.config/lsgo/config.yaml`

```yaml
# ~/.config/lsgo/config.yaml
extensions:
  zig: {icon: "", color: yellow}   # new extension (leading dot and case don't matter)
  go:  {color: red}                # change only the color, keep the default icon
names:
  justfile: {icon: "󰒓", color: cyan}  # exact file name, beats extensions
dir_extensions:
  framework: {icon: "󰆧", color: green}  # directories by extension, like .app bundles
kinds:
  dir: {color: magenta}            # entry kinds, see config.default.yaml
```

- `icon` is any string, usually a Nerd Font glyph. `color` is one of `black red green yellow blue magenta cyan white`.
- A missing config file is fine. A broken one prints a warning to stderr and lsgo falls back to the built-in styles; a single bad entry (unknown color, new entry without an icon) is skipped with a warning.

## Development

```sh
go test ./...
```

The screenshot above was generated from a demo directory with `CLICOLOR_FORCE=1 lsgo -a`.

## License

[MIT](LICENSE)
