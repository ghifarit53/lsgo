package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FileInfo struct {
	name         string // display name (base name)
	path         string // path used for filesystem access
	isSymlink    bool
	isDirectory  bool
	isEmpty      bool
	size         int64
	extension    string // lowercased, without the leading dot
	isExecutable bool
}

// sortFileInfo sorts directories first, then by case-insensitive name.
func sortFileInfo(a []FileInfo) {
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

func getFileInfo(dir, name string) FileInfo {
	info := FileInfo{
		name: name,
		path: filepath.Join(dir, name),
	}

	fi, err := os.Lstat(info.path)
	if err != nil {
		// unreadable file, just return name
		return info
	}

	mode := fi.Mode()
	info.size = fi.Size()
	info.isDirectory = mode.IsDir()
	info.isSymlink = mode&os.ModeSymlink != 0
	info.isExecutable = mode.IsRegular() && mode&0111 != 0
	info.extension = strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))

	if info.isSymlink {
		// follow the link to find out what it points to
		if st, err := os.Stat(info.path); err == nil {
			info.isDirectory = st.IsDir()
			info.size = st.Size()
		}
	}

	if info.isDirectory {
		// check emptiness by reading just 1 entry
		if f, err := os.Open(info.path); err == nil {
			if _, err := f.Readdirnames(1); err == io.EOF {
				info.isEmpty = true
			}
			f.Close()
		}
	} else if info.size == 0 {
		info.isEmpty = true
	}

	return info
}

func createFileInfoArray(dir string, files []string) []FileInfo {
	arr := make([]FileInfo, len(files))
	for i, f := range files {
		arr[i] = getFileInfo(dir, f)
	}
	return arr
}
