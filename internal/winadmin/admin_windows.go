//go:build windows

package winadmin

import "golang.org/x/sys/windows"

// Elevated reads TOKEN_ELEVATION directly. CheckTokenMembership would require
// an impersonation token rather than the primary token of this process.
func Elevated() bool {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}
