package main

import (
	"flag"
	"fmt"
	"os"
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lsgo:", err)
	os.Exit(1)
}

// shouldColor reports whether ANSI colors should be emitted: never with
// NO_COLOR, always with CLICOLOR_FORCE, otherwise only when stdout is a terminal.
func shouldColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if os.Getenv("CLICOLOR_FORCE") != "" && os.Getenv("CLICOLOR_FORCE") != "0" {
		return true
	}
	st, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

func main() {
	showHidden := flag.Bool("a", false, "Show hidden files")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lsgo [-a] [path]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}

	target := "."
	if flag.NArg() == 1 {
		target = flag.Arg(0)
	}

	useColor = shouldColor()

	st, err := os.Stat(target)
	if err != nil {
		fatal(err)
	}

	// A single file: show just that entry.
	if !st.IsDir() {
		e, err := statEntry(target)
		if err != nil {
			fatal(err)
		}
		printIconFilename(e)
		return
	}

	entries, err := readEntries(target, *showHidden)
	if err != nil {
		fatal(err)
	}
	sortEntries(entries)

	for _, e := range entries {
		printIconFilename(e)
	}
}
