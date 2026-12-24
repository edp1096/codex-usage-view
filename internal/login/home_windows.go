package login

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Do not inherit a shared TEMP directory's ACL. Apply the current user's
// inheritable permissions atomically when creating this one disposable home.
func privateHome() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return "", err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	home, err := filepath.Abs(filepath.Join(os.TempDir(), "CodexUsageView-"+rand.Text()))
	if err != nil {
		return "", err
	}
	name, err := windows.UTF16PtrFromString(home)
	if err != nil {
		return "", err
	}
	if err := windows.CreateDirectory(name, &sa); err != nil {
		return "", err
	}
	return home, nil
}
