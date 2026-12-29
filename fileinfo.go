package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Entry struct {
	name         string // display name (base name)
	path         string // path used for filesystem access
	isSymlink    bool
	isBroken     bool // symlink whose target does not exist
	isDirectory  bool
	isEmpty      bool
	extension    string // lowercased, without the leading dot
	isExecutable bool
	isDataless   bool // content is online-only; reading it would download it
}

// sortEntries sorts directories first, then by case-insensitive name.
func sortEntries(a []Entry) {
	sort.Slice(a, func(i, j int) bool {
		if a[i].isDirectory != a[j].isDirectory {
			return a[i].isDirectory
		}
		li, lj := strings.ToLower(a[i].name), strings.ToLower(a[j].name)
		if li != lj {
			return li < lj
		}
		return a[i].name < a[j].name
	})
}

func isTextFile(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	// DetectContentType uses at most 512 bytes
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return false, err
	}

	return strings.HasPrefix(http.DetectContentType(buf[:n]), "text/"), nil
}

// newEntry builds an Entry for name inside dir. fi must come from Lstat
// (os.DirEntry.Info returns exactly that).
func newEntry(dir, name string, fi os.FileInfo) Entry {
	e := Entry{
		name:      name,
		path:      filepath.Join(dir, name),
		extension: strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")),
	}

	mode := fi.Mode()
	size := fi.Size()
	e.isDirectory = mode.IsDir()
	e.isSymlink = mode&os.ModeSymlink != 0
	e.isExecutable = mode.IsRegular() && mode&0111 != 0
	e.isDataless = isDataless(fi)

	if e.isSymlink {
		// follow the link to find out what it points to
		if st, err := os.Stat(e.path); err == nil {
			e.isDirectory = st.IsDir()
			size = st.Size()
		} else {
			e.isBroken = true
		}
	}

	if e.isDirectory {
		// check emptiness by reading just 1 entry
		if f, err := os.Open(e.path); err == nil {
			if _, err := f.Readdirnames(1); err == io.EOF {
				e.isEmpty = true
			}
			f.Close()
		}
	} else if !e.isBroken && size == 0 {
		e.isEmpty = true
	}

	return e
}

// readEntries lists dir. Hidden files are skipped unless showHidden is set.
func readEntries(dir string, showHidden bool) ([]Entry, error) {
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, 0, len(des))
	for _, de := range des {
		name := de.Name()
		if !showHidden && strings.HasPrefix(name, ".") {
			continue
		}
		fi, err := de.Info()
		if err != nil {
			// vanished or unreadable: show the bare name
			entries = append(entries, Entry{name: name, path: filepath.Join(dir, name)})
			continue
		}
		entries = append(entries, newEntry(dir, name, fi))
	}
	return entries, nil
}

// statEntry builds an Entry for a single path given on the command line.
func statEntry(path string) (Entry, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return Entry{}, err
	}
	return newEntry(filepath.Dir(path), filepath.Base(path), fi), nil
}
