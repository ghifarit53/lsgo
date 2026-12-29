package main

import (
	"fmt"
	"io"
)

// defaultTreeDepth counts the listed directory itself, so 2 means the
// directory and the contents of its subdirectories.
const defaultTreeDepth = 2

// writeTree prints dir and its subdirectories down to maxDepth levels.
// Symlinked directories are shown but not followed, which avoids loops.
func writeTree(w io.Writer, dir string, showHidden bool, maxDepth int) error {
	top, err := readEntries(dir, showHidden)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, formatStyled(styles.kinds["dir"], dir))

	var walk func(entries []Entry, prefix string, depth int)
	walk = func(entries []Entry, prefix string, depth int) {
		sortEntries(entries)
		for i, e := range entries {
			branch, indent := "├── ", "│   "
			if i == len(entries)-1 {
				branch, indent = "└── ", "    "
			}
			fmt.Fprintln(w, prefix+branch+formatEntry(e))

			if e.isDirectory && !e.isSymlink && depth < maxDepth {
				// unreadable subdirectories are shown without children
				if children, err := readEntries(e.path, showHidden); err == nil {
					walk(children, prefix+indent, depth+1)
				}
			}
		}
	}
	walk(top, "", 1)
	return nil
}
