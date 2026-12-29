package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func entryFor(t *testing.T, dir, name string) Entry {
	t.Helper()
	fi, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return newEntry(dir, name, fi)
}

func TestReadEntriesHidden(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "x", 0o644)
	write(t, filepath.Join(dir, ".hidden"), "x", 0o644)

	got, err := readEntries(dir, false)
	if err != nil || len(got) != 1 || got[0].name != "a.txt" {
		t.Fatalf("without -a: got %v, err %v", got, err)
	}
	got, err = readEntries(dir, true)
	if err != nil || len(got) != 2 {
		t.Fatalf("with -a: got %v, err %v", got, err)
	}
}

func TestReadEntriesMissingDir(t *testing.T) {
	if _, err := readEntries(filepath.Join(t.TempDir(), "nope"), false); err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestSortEntries(t *testing.T) {
	entries := []Entry{
		{name: "Zebra"},
		{name: "apple"},
		{name: "src", isDirectory: true},
		{name: "Banana"},
		{name: "assets", isDirectory: true},
	}
	sortEntries(entries)

	want := []string{"assets", "src", "apple", "Banana", "Zebra"}
	for i, w := range want {
		if entries[i].name != w {
			t.Fatalf("position %d: got %q, want %q (all: %v)", i, entries[i].name, w, entries)
		}
	}
}

func TestEntryFlags(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "empty"), "", 0o644)
	write(t, filepath.Join(dir, "run.sh"), "#!/bin/sh\n", 0o755)
	if err := os.Mkdir(filepath.Join(dir, "emptydir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "full"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "full", "f"), "x", 0o644)

	if e := entryFor(t, dir, "empty"); !e.isEmpty || e.isExecutable {
		t.Errorf("empty file: %+v", e)
	}
	if e := entryFor(t, dir, "run.sh"); !e.isExecutable || e.isEmpty {
		t.Errorf("executable: %+v", e)
	}
	if e := entryFor(t, dir, "emptydir"); !e.isDirectory || !e.isEmpty || e.isExecutable {
		t.Errorf("empty dir: %+v", e)
	}
	if e := entryFor(t, dir, "full"); !e.isDirectory || e.isEmpty {
		t.Errorf("non-empty dir: %+v", e)
	}
}

func TestSymlinks(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "target.txt"), "hello", 0o644)
	if err := os.Mkdir(filepath.Join(dir, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{
		"file_link":   "target.txt",
		"dir_link":    "d",
		"broken_link": "missing",
	} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Skipf("symlinks unsupported: %v", err)
		}
	}

	if e := entryFor(t, dir, "file_link"); !e.isSymlink || e.isDirectory || e.isBroken || e.isExecutable {
		t.Errorf("file link: %+v", e)
	}
	if e := entryFor(t, dir, "dir_link"); !e.isSymlink || !e.isDirectory || !e.isEmpty {
		t.Errorf("dir link: %+v", e)
	}
	e := entryFor(t, dir, "broken_link")
	if !e.isSymlink || !e.isBroken || e.isEmpty {
		t.Errorf("broken link: %+v", e)
	}
	if getStyle(e) != styles.kinds["file_broken"] {
		t.Errorf("broken link should use the file_broken style")
	}
}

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

func TestStatEntryMissing(t *testing.T) {
	if _, err := statEntry(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error")
	}
}

func TestWriteTree(t *testing.T) {
	useColor = false
	dir := t.TempDir()
	mk := func(p string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, p), "x", 0o644)
	}
	mk("a/b/deep.txt")
	mk("a/one.txt")
	mk("top.txt")
	mk(".hidden/h.txt")

	render := func(hidden bool, depth int) string {
		var sb strings.Builder
		if err := writeTree(&sb, dir, hidden, depth); err != nil {
			t.Fatal(err)
		}
		// drop the header line, it contains the temp dir path
		return strings.SplitN(sb.String(), "\n", 2)[1]
	}
	line := func(prefix string, e Entry) string { return prefix + formatEntry(e) + "\n" }
	d := func(n string) Entry { return Entry{name: n, isDirectory: true} }
	f := func(n string) Entry { return Entry{name: n, extension: "txt", size: 1} }

	// depth 1: just the top level, no nesting
	want := line("├── ", d("a")) + line("└── ", f("top.txt"))
	if got := render(false, 1); got != want {
		t.Errorf("depth 1:\n%s\nwant:\n%s", got, want)
	}

	// default depth: one level inside subdirectories, "b" is not expanded
	want = line("├── ", d("a")) +
		line("│   ├── ", d("b")) +
		line("│   └── ", f("one.txt")) +
		line("└── ", f("top.txt"))
	if got := render(false, defaultTreeDepth); got != want {
		t.Errorf("default depth:\n%s\nwant:\n%s", got, want)
	}

	// depth 3 reaches deep.txt; -a adds the hidden directory
	got := render(true, 3)
	for _, s := range []string{"deep.txt", ".hidden", "h.txt"} {
		if !strings.Contains(got, s) {
			t.Errorf("depth 3 with -a: missing %q in\n%s", s, got)
		}
	}
	if strings.Contains(render(false, 3), ".hidden") {
		t.Error("hidden directory shown without -a")
	}
}

func TestWriteTreeDoesNotFollowSymlinks(t *testing.T) {
	useColor = false
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "real", "f.txt"), "x", 0o644)
	if err := os.Symlink(dir, filepath.Join(dir, "real", "loop")); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	var sb strings.Builder
	if err := writeTree(&sb, dir, false, 10); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(sb.String(), "loop"); n != 1 {
		t.Errorf("loop link should appear once, got %d:\n%s", n, sb.String())
	}
}

func TestWriteTreeMissingDir(t *testing.T) {
	if err := writeTree(io.Discard, filepath.Join(t.TempDir(), "nope"), false, 2); err == nil {
		t.Fatal("expected error")
	}
}
