//go:build !unix && !windows

package cleaner

import "io/fs"

func fileIDFrom(path string, info fs.FileInfo) (fileID, bool) {
	_, _ = path, info
	return fileID{}, false
}
