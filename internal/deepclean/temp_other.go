//go:build !unix

package deepclean

import "os"

func ownedByCurrentUser(os.FileInfo) bool { return true }
