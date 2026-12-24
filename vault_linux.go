package main

import (
	"golang.org/x/sys/unix"
	"os"
)

func commitVault(name, path string, create bool) error {
	if !create {
		return os.Rename(name, path)
	}
	return unix.Renameat2(unix.AT_FDCWD, name, unix.AT_FDCWD, path, unix.RENAME_NOREPLACE)
}
