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
| `NO_COLOR`          | Disable colors                       |
| `CLICOLOR_FORCE=1`  | Force colors even when not a TTY     |

## Icons

Icons are picked in this order:

1. Entry kind: directory (empty / symlink variants), broken symlink, symlink, executable, empty file
2. Exact file name, e.g. `Makefile`, `Dockerfile`, `go.mod`, `.gitignore`
3. File extension (case-insensitive), e.g. `.go`, `.PNG`
4. Content sniffing: unknown files that look like text get a text icon
5. A generic file icon

To add or change an icon, edit `extStyle` (extensions) or `nameStyle` (exact names) in `filestyle.go`.

## Development

```sh
go test ./...
```

The screenshot above was generated from a demo directory with `CLICOLOR_FORCE=1 lsgo -a`.

## License

[MIT](LICENSE)
