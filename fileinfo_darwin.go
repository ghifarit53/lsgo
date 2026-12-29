package main

import (
	"os"
	"syscall"
)

// sfDataless is SF_DATALESS from <sys/stat.h>: the file's content lives in
// the cloud (iCloud Drive, Dropbox, OneDrive) and reading it downloads it.
const sfDataless = 0x40000000

func isDataless(fi os.FileInfo) bool {
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && st.Flags&sfDataless != 0
}
