package main

import "os"

// dirLoadedMsg is sent when a directory has been successfully read.
type dirLoadedMsg struct {
	path    string
	entries []os.DirEntry
}

// errMsg is sent when an error occurs.
type errMsg struct {
	err error
}
