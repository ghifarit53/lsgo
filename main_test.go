package main

import "testing"

func TestShouldColor(t *testing.T) {
	cases := []struct {
		noColor, force string
		want           bool
	}{
		{"1", "1", false}, // NO_COLOR wins over CLICOLOR_FORCE
		{"", "1", true},   // an empty NO_COLOR is ignored
		{"", "yes", true},
	}
	for _, tc := range cases {
		t.Setenv("NO_COLOR", tc.noColor)
		t.Setenv("CLICOLOR_FORCE", tc.force)
		if got := shouldColor(); got != tc.want {
			t.Errorf("NO_COLOR=%q CLICOLOR_FORCE=%q: got %v, want %v", tc.noColor, tc.force, got, tc.want)
		}
	}
}

// CLICOLOR_FORCE=0 must behave like unset: the result then depends only on
// whether stdout is a terminal.
func TestClicolorForceZeroIsUnset(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "0")
	zero := shouldColor()
	t.Setenv("CLICOLOR_FORCE", "")
	if unset := shouldColor(); zero != unset {
		t.Errorf("CLICOLOR_FORCE=0 gave %v, unset gave %v", zero, unset)
	}
}
