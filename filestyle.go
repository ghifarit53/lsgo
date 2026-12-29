package main

import (
	"fmt"
	"strings"
)

const (
	Reset   = "\033[0m"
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

// styles that depend on the kind of entry rather than its name
var (
	defaultStyle         = FileStyle{"󰈔", White}
	textStyle            = FileStyle{"󰈙", White}
	dirStyle             = FileStyle{"󰉋", Blue}
	dirSymlinkStyle      = FileStyle{"󰉋", Cyan}
	dirEmptyStyle        = FileStyle{"󰉖", Blue}
	dirEmptySymlinkStyle = FileStyle{"󰉖", Cyan}
	fileEmptyStyle       = FileStyle{"󰈤", White}
	fileSymlinkStyle     = FileStyle{"󰌹", Cyan}
	fileBrokenStyle      = FileStyle{"\U000F0338", Red}
	fileExecutableStyle  = FileStyle{"", Red}
)

// styles keyed by lowercased file extension (without the dot)
var extStyle = map[string]FileStyle{
	// programming languages
	"c":     {"", Magenta},
	"cpp":   {"", Blue},
	"cs":    {"", Magenta},
	"css":   {"", Green},
	"dart":  {"", Cyan},
	"ex":    {"", Magenta},
	"fnl":   {"", Green},
	"fnlm":  {"", Green},
	"fish":  {"󰐤", Magenta},
	"gd":    {"", Blue},
	"go":    {"", Blue},
	"h":     {"󰬏", Blue},
	"hh":    {"󰬏", Blue},
	"hpp":   {"󰬏", Blue},
	"hs":    {"", Magenta},
	"html":  {"", Green},
	"java":  {"", Red},
	"js":    {"", Yellow},
	"jsx":   {"", Yellow},
	"kt":    {"", Magenta},
	"kts":   {"", Red},
	"lua":   {"", Blue},
	"m":     {"󰬔", Blue},
	"perl":  {"", Blue},
	"php":   {"", Magenta},
	"py":    {"", Yellow},
	"r":     {"", Blue},
	"rb":    {"", Red},
	"rs":    {"", Blue},
	"sass":  {"", Red},
	"scala": {"", Red},
	"sh":    {"󰐤", Magenta},
	"swift": {"󰛥", Red},
	"ts":    {"", Blue},
	"typ":   {"", Cyan},
	"tsx":   {"", Blue},
	"vue":   {"", Green},
	"zsh":   {"󰐤", Magenta},

	// audio files
	"aac": {"󰝚", Red},
	"m4a": {"󰝚", Red},
	"mp3": {"󰝚", Red},
	"ogg": {"󰝚", Red},

	"flac": {"󱑽", Red},
	"opus": {"󱑽", Red},
	"wav":  {"󱑽", Red},

	// video files
	"3gp":  {"󰎁", Red},
	"flv":  {"󰎁", Red},
	"wmv":  {"󰎁", Red},
	"avi":  {"󰎁", Red},
	"mkv":  {"󰎁", Red},
	"mov":  {"󰎁", Red},
	"mp4":  {"󰎁", Red},
	"webm": {"󰎁", Red},

	// image files
	"bmp":  {"󰋩", Blue},
	"gif":  {"󰵸", Blue},
	"heic": {"󰋩", Blue},
	"jpeg": {"󰋩", Blue},
	"jpg":  {"󰋩", Blue},
	"png":  {"󰋩", Blue},
	"svg":  {"󰋩", Blue},
	"tif":  {"󰋩", Blue},
	"tiff": {"󰋩", Blue},
	"webp": {"󰋩", Blue},

	// icon files
	"icns": {"", Blue},
	"ico":  {"", Blue},

	// documents
	"doc":  {"󰈬", Blue},
	"docx": {"󰈬", Blue},
	"epub": {"󰂺", Green},
	"md":   {"", White},
	"mobi": {"󰂺", Green},
	"odp":  {"󰈧", Red},
	"ods":  {"󰈛", Green},
	"odt":  {"󰈬", Blue},
	"pdf":  {"", Red},
	"ppt":  {"󰈧", Red},
	"pptx": {"󰈧", Red},
	"rtf":  {"󱘍", White},
	"tex":  {"", White},
	"xls":  {"󰈛", Green},
	"xlsx": {"󰈛", Green},

	// archives
	"7z":  {"󰗄", Green},
	"bz2": {"󰗄", Green},
	"gz":  {"󰗄", Green},
	"rar": {"󰗄", Green},
	"tar": {"󰗄", Green},
	"xz":  {"󰗄", Green},
	"zip": {"󰗄", Green},

	// design graphics
	"ai":    {"", Red},
	"blend": {"", Red},
	"fbx":   {"󰆦", Cyan},
	"psd":   {"", Blue},
	"stl":   {"󰆦", Cyan},

	// disc image
	"dmg": {"󰻂", White},
	"iso": {"󰻂", White},

	// font files
	"otf":   {"", White},
	"ttf":   {"", White},
	"woff":  {"", White},
	"woff2": {"", White},

	// console games
	"gb":  {"󰺵", Blue},
	"gba": {"󰺵", Blue},
	"gbc": {"󰺵", Blue},

	// configuration files
	"ini":   {"󰒓", White},
	"plist": {"󰒓", White},
	"toml":  {"󰒓", White},
	"xml":   {"󰗀", White},
	"yaml":  {"󰒓", White},
	"yml":   {"󰒓", White},
	"env":   {"󰇽", Yellow},

	// text data
	"csv":  {"󰸫", White},
	"json": {"", Yellow},
	"lock": {"󰌾", Yellow},

	// misc
	"apk":   {"", Green},
	"exe":   {"", Blue},
	"fit":   {"󰥛", Red},
	"gpx":   {"󰍒", Green},
	"ics":   {"", Red},
	"ipynb": {"󰺂", Blue},
	"jar":   {"", Blue},
	"pkg":   {"󰏓", Yellow},
	"sav":   {"󰆓", Blue},
	"tcx":   {"󰍒", Green},
	"txt":   {"󰈙", White},
}

// useColor controls whether ANSI colors are printed; set in main.
var useColor = true

// styles for well-known files, matched by lowercased exact name
var nameStyle = map[string]FileStyle{
	"makefile":       {"󰒓", White},
	"dockerfile":     {"󰒓", Cyan},
	"license":        {"󰈙", Yellow},
	"go.mod":         {"", Blue},
	"go.sum":         {"", Blue},
	".gitignore":     {"󰒓", Red},
	".gitattributes": {"󰒓", Red},
	".gitmodules":    {"󰒓", Red},
}

func getStyle(e Entry) FileStyle {
	if e.isDirectory {
		switch {
		case e.isSymlink && e.isEmpty:
			return dirEmptySymlinkStyle
		case e.isSymlink:
			return dirSymlinkStyle
		case e.isEmpty:
			return dirEmptyStyle
		}
		return dirStyle
	}

	switch {
	case e.isBroken:
		return fileBrokenStyle
	case e.isSymlink:
		return fileSymlinkStyle
	case e.isExecutable:
		return fileExecutableStyle
	case e.isEmpty:
		return fileEmptyStyle
	}

	if style, ok := nameStyle[strings.ToLower(e.name)]; ok {
		return style
	}
	if style, ok := extStyle[e.extension]; ok && e.extension != "" {
		return style
	}
	if isText, err := isTextFile(e.path); err == nil && isText {
		return textStyle
	}
	return defaultStyle
}

// formatStyled renders an icon and name using the given style.
func formatStyled(style FileStyle, name string) string {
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
