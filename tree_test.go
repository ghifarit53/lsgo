package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
