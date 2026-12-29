package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed config.default.yaml
var defaultConfig []byte

// styleSpec is one entry of the config file. Empty fields mean "keep the
// default" when overriding an existing entry.
type styleSpec struct {
	Icon  string `yaml:"icon"`
	Color string `yaml:"color"`
}

type configFile struct {
	Kinds      map[string]styleSpec `yaml:"kinds"`
	Names      map[string]styleSpec `yaml:"names"`
	Extensions map[string]styleSpec `yaml:"extensions"`
	DirExts    map[string]styleSpec `yaml:"dir_extensions"`
}

// styleSet holds every icon/color lookup table.
type styleSet struct {
	kinds map[string]FileStyle // keyed by kind, see kindNames
	names map[string]FileStyle // lowercased exact file name
	exts  map[string]FileStyle // lowercased extension without the dot
	dirs  map[string]FileStyle // same, but for directories such as .app bundles
}

// kindNames are the keys allowed under "kinds".
var kindNames = []string{
	"default", "text",
	"dir", "dir_symlink", "dir_empty", "dir_empty_symlink",
	"file_empty", "file_symlink", "file_broken", "file_executable",
}

var colorCodes = map[string]string{
	"black":   Black,
	"red":     Red,
	"green":   Green,
	"yellow":  Yellow,
	"blue":    Blue,
	"magenta": Magenta,
	"cyan":    Cyan,
	"white":   White,
}

// styles is the active style table: the embedded defaults, plus the user's
// config once loadUserConfig has run.
var styles = mustDefaultStyles()

func mustDefaultStyles() *styleSet {
	s := &styleSet{
		kinds: map[string]FileStyle{},
		names: map[string]FileStyle{},
		exts:  map[string]FileStyle{},
		dirs:  map[string]FileStyle{},
	}
	var warnings bytes.Buffer
	if err := s.apply(defaultConfig, "built-in config", &warnings); err != nil {
		panic(err)
	}
	if warnings.Len() > 0 {
		panic("built-in config: " + warnings.String())
	}
	for _, k := range kindNames {
		if _, ok := s.kinds[k]; !ok {
			panic("built-in config: missing kind " + k)
		}
	}
	return s
}

// configPath returns where the user's config lives:
// $LSGO_CONFIG, else $XDG_CONFIG_HOME/lsgo/config.yaml,
// else ~/.config/lsgo/config.yaml. It is empty if no home can be found.
func configPath() string {
	if p := os.Getenv("LSGO_CONFIG"); p != "" {
		return p
	}
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "lsgo", "config.yaml")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "lsgo", "config.yaml")
	}
	return ""
}

// loadUserConfig merges the user's config over s. A missing file is fine;
// problems are reported to warn and never stop lsgo from listing files.
func (s *styleSet) loadUserConfig(path string, warn io.Writer) {
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		fmt.Fprintf(warn, "lsgo: %v\n", err)
		return
	}
	if err := s.apply(data, path, warn); err != nil {
		fmt.Fprintf(warn, "lsgo: %v (using built-in styles)\n", err)
	}
}

// apply parses data and merges it into s. A syntax error or unknown
// top-level key aborts without changing s; a bad single entry is reported
// to warn and skipped.
func (s *styleSet) apply(data []byte, source string, warn io.Writer) error {
	var cf configFile
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cf); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", source, err)
	}

	merge := func(table map[string]FileStyle, section string, specs map[string]styleSpec, key func(string) string) {
		names := make([]string, 0, len(specs))
		for k := range specs {
			names = append(names, k)
		}
		sort.Strings(names) // stable warning order

		for _, raw := range names {
			spec := specs[raw]
			k := key(raw)
			prev, exists := table[k]

			style := prev
			if spec.Icon != "" {
				style.Icon = spec.Icon
			}
			if spec.Color != "" {
				code, ok := colorCodes[strings.ToLower(spec.Color)]
				if !ok {
					fmt.Fprintf(warn, "lsgo: %s: %s.%s: unknown color %q (skipped)\n", source, section, raw, spec.Color)
					continue
				}
				style.Color = code
			} else if !exists {
				style.Color = White
			}
			if style.Icon == "" {
				fmt.Fprintf(warn, "lsgo: %s: %s.%s: icon is required (skipped)\n", source, section, raw)
				continue
			}
			table[k] = style
		}
	}

	kindKey := func(k string) string { return k }
	for k := range cf.Kinds {
		if !isKindName(k) {
			fmt.Fprintf(warn, "lsgo: %s: kinds.%s: unknown kind, expected one of %s (skipped)\n", source, k, strings.Join(kindNames, ", "))
			delete(cf.Kinds, k)
		}
	}
	merge(s.kinds, "kinds", cf.Kinds, kindKey)
	merge(s.names, "names", cf.Names, strings.ToLower)
	extKey := func(k string) string {
		return strings.ToLower(strings.TrimPrefix(k, "."))
	}
	merge(s.exts, "extensions", cf.Extensions, extKey)
	merge(s.dirs, "dir_extensions", cf.DirExts, extKey)
	return nil
}

func isKindName(k string) bool {
	for _, n := range kindNames {
		if n == k {
			return true
		}
	}
	return false
}
