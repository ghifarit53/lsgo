package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStyles(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "main.go"), "package main", 0o644)
	write(t, filepath.Join(dir, "PHOTO.JPG"), "x", 0o644)
	write(t, filepath.Join(dir, "Makefile"), "all:", 0o644)
	write(t, filepath.Join(dir, "go.mod"), "module x", 0o644)
	write(t, filepath.Join(dir, "notes.unknownext"), "plain text", 0o644)
	write(t, filepath.Join(dir, "blob.unknownext"), "\x00\x01\x02\x03\xff\xfe", 0o644)
	write(t, filepath.Join(dir, "x.sh"), "echo", 0o755)

	tests := []struct {
		name string
		want FileStyle
	}{
		{"main.go", styles.exts["go"]},
		{"PHOTO.JPG", styles.exts["jpg"]}, // case-insensitive extension
		{"Makefile", styles.names["makefile"]},
		{"go.mod", styles.names["go.mod"]}, // exact name beats extension
		{"notes.unknownext", styles.kinds["text"]},
		{"blob.unknownext", styles.kinds["default"]},
		{"x.sh", styles.kinds["file_executable"]},
	}
	for _, tc := range tests {
		if got := getStyle(entryFor(t, dir, tc.name)); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestDirectoryStyles(t *testing.T) {
	cases := []struct {
		e    Entry
		want FileStyle
	}{
		{Entry{isDirectory: true}, styles.kinds["dir"]},
		{Entry{isDirectory: true, isEmpty: true}, styles.kinds["dir_empty"]},
		{Entry{isDirectory: true, isSymlink: true}, styles.kinds["dir_symlink"]},
		{Entry{isDirectory: true, isSymlink: true, isEmpty: true}, styles.kinds["dir_empty_symlink"]},
	}
	for _, tc := range cases {
		if got := getStyle(tc.e); got != tc.want {
			t.Errorf("%+v: got %+v, want %+v", tc.e, got, tc.want)
		}
	}
}

func TestDirectoryExtensions(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"Safari.app", "Notes.APP", "folder.go", "Empty.app"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// give everything but Empty.app a child so only the extension decides
	for _, d := range []string{"Safari.app", "Notes.APP", "folder.go"} {
		write(t, filepath.Join(dir, d, "f"), "x", 0o644)
	}

	app := styles.dirs["app"]
	if app.Icon == "" || app == styles.kinds["dir"] {
		t.Fatalf("default config should define a distinct app style, got %+v", app)
	}
	for _, name := range []string{"Safari.app", "Notes.APP", "Empty.app"} {
		if got := getStyle(entryFor(t, dir, name)); got != app {
			t.Errorf("%s: got %+v, want app style", name, got)
		}
	}
	// a directory is never styled by the *file* extension table
	if got := getStyle(entryFor(t, dir, "folder.go")); got != styles.kinds["dir"] {
		t.Errorf("folder.go: got %+v, want plain dir style", got)
	}

	// symlinks to bundles keep the symlink style
	if err := os.Symlink(filepath.Join(dir, "Safari.app"), filepath.Join(dir, "link.app")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}
	if got := getStyle(entryFor(t, dir, "link.app")); got != styles.kinds["dir_symlink"] {
		t.Errorf("link.app: got %+v, want dir_symlink", got)
	}
}

func TestControlCharsInNames(t *testing.T) {
	useColor = false
	got := formatEntry(Entry{name: "a\x1b[2Jb\nc\u202egpj.exe", extension: "txt"})
	if strings.ContainsAny(got, "\x1b\n\u202e") {
		t.Errorf("control characters leaked: %q", got)
	}
}

func TestDatalessFilesAreNotSniffed(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "notes.unknownext"), "plain text", 0o644)
	e := entryFor(t, dir, "notes.unknownext")
	if got := getStyle(e); got != styles.kinds["text"] {
		t.Fatalf("local file: got %+v, want text style", got)
	}
	e.isDataless = true
	readsText = func(string) (bool, error) {
		t.Fatal("dataless file was read")
		return false, nil
	}
	defer func() { readsText = isTextFile }()
	if got := getStyle(e); got != styles.kinds["default"] {
		t.Errorf("dataless file: got %+v, want default style (no read)", got)
	}
}

func TestLegitimateInvisibleCharsStay(t *testing.T) {
	for _, n := range []string{"👨‍👩‍👧 family.txt", "می‌خواهم.txt", "a\u200eb"} {
		if got := safeName(n); got != n {
			t.Errorf("safeName(%q) = %q, want it unchanged", n, got)
		}
	}
}
