package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfigIsComplete(t *testing.T) {
	s := mustDefaultStyles() // panics on a bad or incomplete built-in config
	if len(s.exts) < 100 || len(s.names) == 0 {
		t.Fatalf("suspiciously small defaults: %d exts, %d names", len(s.exts), len(s.names))
	}
	for name, st := range s.exts {
		if st.Icon == "" || st.Color == "" {
			t.Errorf("ext %q has an empty icon or color: %+v", name, st)
		}
	}
}

func apply(t *testing.T, s *styleSet, yaml string) string {
	t.Helper()
	var warn strings.Builder
	if err := s.apply([]byte(yaml), "test.yaml", &warn); err != nil {
		t.Fatalf("apply: %v", err)
	}
	return warn.String()
}

func TestConfigAddsAndOverrides(t *testing.T) {
	s := mustDefaultStyles()
	goBefore := s.exts["go"]

	warn := apply(t, s, `
extensions:
  ".Zig":  {icon: "Z", color: Yellow}   # new: leading dot, any case
  go:      {color: red}                 # override color only
  rs:      {icon: "R"}                  # override icon only
names:
  Justfile: {icon: "J", color: cyan}
dir_extensions:
  ".Framework": {icon: "F", color: green}
  app: {color: red}
kinds:
  dir: {color: magenta}
`)
	if warn != "" {
		t.Errorf("unexpected warnings: %s", warn)
	}
	if got := s.exts["zig"]; got != (FileStyle{"Z", Yellow}) {
		t.Errorf("new ext: %+v", got)
	}
	if got := s.exts["go"]; got.Icon != goBefore.Icon || got.Color != Red {
		t.Errorf("color-only override: %+v", got)
	}
	if got := s.exts["rs"]; got.Icon != "R" {
		t.Errorf("icon-only override: %+v", got)
	}
	if got := s.names["justfile"]; got != (FileStyle{"J", Cyan}) {
		t.Errorf("new name: %+v", got)
	}
	if got := s.dirs["framework"]; got != (FileStyle{"F", Green}) {
		t.Errorf("new dir ext: %+v", got)
	}
	if got := s.dirs["app"]; got.Color != Red || got.Icon != mustDefaultStyles().dirs["app"].Icon {
		t.Errorf("dir ext override: %+v", got)
	}
	if got := s.kinds["dir"]; got.Color != Magenta || got.Icon == "" {
		t.Errorf("kind override: %+v", got)
	}
	// untouched defaults survive
	if s.exts["py"] != mustDefaultStyles().exts["py"] {
		t.Error("unrelated default changed")
	}
}

func TestNewEntryDefaultsColorToWhite(t *testing.T) {
	s := mustDefaultStyles()
	apply(t, s, "extensions:\n  foo: {icon: F}\n")
	if got := s.exts["foo"]; got != (FileStyle{"F", White}) {
		t.Errorf("got %+v", got)
	}
}

func TestConfigBadEntriesAreSkipped(t *testing.T) {
	s := mustDefaultStyles()
	before := s.exts["go"]
	warn := apply(t, s, `
extensions:
  go:  {color: chartreuse}
  foo: {color: red}
kinds:
  banana: {icon: B}
`)
	for _, want := range []string{"unknown color", "icon is required", "unknown kind"} {
		if !strings.Contains(warn, want) {
			t.Errorf("warnings missing %q:\n%s", want, warn)
		}
	}
	if s.exts["go"] != before {
		t.Error("entry with a bad color should be left unchanged")
	}
	if _, ok := s.exts["foo"]; ok {
		t.Error("entry without an icon should not be added")
	}
}

func TestConfigSyntaxErrorChangesNothing(t *testing.T) {
	for name, yaml := range map[string]string{
		"bad yaml":      "extensions: [unclosed",
		"unknown field": "extensionz:\n  go: {icon: x}\n",
		"wrong type":    "extensions:\n  go: red\n",
	} {
		s := mustDefaultStyles()
		var warn strings.Builder
		if err := s.apply([]byte(yaml), "t.yaml", &warn); err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if s.exts["go"] != mustDefaultStyles().exts["go"] {
			t.Errorf("%s: styles changed despite error", name)
		}
	}
}

func TestEmptyConfigIsFine(t *testing.T) {
	s := mustDefaultStyles()
	if w := apply(t, s, ""); w != "" {
		t.Errorf("warnings: %s", w)
	}
	if w := apply(t, s, "# just a comment\n"); w != "" {
		t.Errorf("warnings: %s", w)
	}
}

func TestLoadUserConfigFile(t *testing.T) {
	dir := t.TempDir()
	var warn strings.Builder

	// missing file: silent, defaults kept
	s := mustDefaultStyles()
	s.loadUserConfig(filepath.Join(dir, "nope.yaml"), &warn)
	if warn.Len() != 0 {
		t.Errorf("missing file warned: %s", warn.String())
	}

	// real file
	p := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(p, []byte("extensions:\n  zig: {icon: Z, color: yellow}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.loadUserConfig(p, &warn)
	if s.exts["zig"].Icon != "Z" || warn.Len() != 0 {
		t.Errorf("file not applied: %+v, warnings %q", s.exts["zig"], warn.String())
	}

	// broken file: warns, keeps what was there
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("extensions: [oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.loadUserConfig(bad, &warn)
	if !strings.Contains(warn.String(), "bad.yaml") || s.exts["zig"].Icon != "Z" {
		t.Errorf("broken file handling: %q", warn.String())
	}
}

func TestConfigPath(t *testing.T) {
	t.Setenv("LSGO_CONFIG", "/x/custom.yaml")
	if got := configPath(); got != "/x/custom.yaml" {
		t.Errorf("LSGO_CONFIG: %q", got)
	}
	t.Setenv("LSGO_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got := configPath(); got != filepath.Join("/xdg", "lsgo", "config.yaml") {
		t.Errorf("XDG_CONFIG_HOME: %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/u")
	if got := configPath(); got != filepath.Join("/home/u", ".config", "lsgo", "config.yaml") {
		t.Errorf("home fallback: %q", got)
	}
}
