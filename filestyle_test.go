package main

import (
	"path/filepath"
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
