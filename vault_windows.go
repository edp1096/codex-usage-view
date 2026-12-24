package main

import "golang.org/x/sys/windows"

func commitVault(name, path string, create bool) error {
	src, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if !create {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	err = windows.MoveFileEx(src, dst, flags)

	return err
}
