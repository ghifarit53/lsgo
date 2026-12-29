package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "lsgo:", err)
	os.Exit(1)
}

// shouldColor reports whether ANSI colors should be emitted.
func shouldColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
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
		printIconFilename(getFileInfo(filepath.Dir(target), filepath.Base(target)))
		return
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		fatal(err)
	}

	files := make([]string, 0, len(entries))
	for _, v := range entries {
		if *showHidden || !strings.HasPrefix(v.Name(), ".") {
			files = append(files, v.Name())
		}
	}

	fileInfo := createFileInfoArray(target, files)
	sortFileInfo(fileInfo)

	for _, v := range fileInfo {
		printIconFilename(v)
	}
}
