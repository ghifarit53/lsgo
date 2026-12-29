package main

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	Reset   = "\033[0m"
	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
)

type FileStyle struct {
	Icon  string
	Color string
}

func getStyle(e Entry) FileStyle {
	k := styles.kinds

	if e.isDirectory {
		if !e.isSymlink && e.extension != "" {
			if style, ok := styles.dirs[e.extension]; ok {
				return style
			}
		}
		switch {
		case e.isSymlink && e.isEmpty:
			return k["dir_empty_symlink"]
		case e.isSymlink:
			return k["dir_symlink"]
		case e.isEmpty:
			return k["dir_empty"]
		}
		return k["dir"]
	}

	switch {
	case e.isBroken:
		return k["file_broken"]
	case e.isSymlink:
		return k["file_symlink"]
	case e.isExecutable:
		return k["file_executable"]
	case e.isEmpty:
		return k["file_empty"]
	}

	if style, ok := styles.names[strings.ToLower(e.name)]; ok {
		return style
	}
	if style, ok := styles.exts[e.extension]; ok && e.extension != "" {
		return style
	}
	// never read online-only files: that would download them
	if !e.isDataless {
		if isText, err := readsText(e.path); err == nil && isText {
			return k["text"]
		}
	}
	return k["default"]
}

// readsText is a variable so tests can check that a file is not read.
var readsText = isTextFile

// useColor controls whether ANSI colors are printed; set in main.
var useColor = true

// safeName replaces control characters (escape codes, newlines) and the
// bidirectional override and isolate characters (U+202A-202E, U+2066-2069)
// with "?", so a crafted file name cannot drive the terminal, fake extra lines
// or spoof an extension. Other invisible characters, such as the zero-width
// joiners used in emoji and Persian, are legitimate and stay.
func safeName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069 {
			return '?'
		}
		return r
	}, name)
}

// formatStyled renders an icon and name using the given style.
func formatStyled(style FileStyle, name string) string {
	name = safeName(name)
	if !useColor {
		return style.Icon + " " + name
	}
	return style.Color + style.Icon + " " + Reset + name
}

func formatEntry(e Entry) string {
	return formatStyled(getStyle(e), e.name)
}

func printIconFilename(e Entry) {
	fmt.Println(formatEntry(e))
}
