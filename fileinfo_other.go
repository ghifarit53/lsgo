//go:build !darwin

package main

import "os"

func isDataless(os.FileInfo) bool { return false }
