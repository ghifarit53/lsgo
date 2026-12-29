package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFileIsNotDataless(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	write(t, p, "x", 0o644)
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if isDataless(fi) {
		t.Error("a normal local file must not be reported as dataless")
	}
}
