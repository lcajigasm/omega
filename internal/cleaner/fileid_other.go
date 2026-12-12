//go:build !unix

package cleaner

import "io/fs"

func fileIDFromInfo(info fs.FileInfo) (fileID, bool) {
	return fileID{}, false
}
