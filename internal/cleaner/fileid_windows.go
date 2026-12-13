//go:build windows

package cleaner

import (
	"io/fs"

	"golang.org/x/sys/windows"
)

func fileIDFrom(path string, info fs.FileInfo) (fileID, bool) {
	_ = info
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fileID{}, false
	}
	h, err := windows.CreateFile(
		p,
		0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return fileID{}, false
	}
	defer windows.CloseHandle(h)

	var fi windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &fi); err != nil {
		return fileID{}, false
	}
	ino := uint64(fi.FileIndexHigh)<<32 | uint64(fi.FileIndexLow)
	return fileID{dev: uint64(fi.VolumeSerialNumber), ino: ino}, true
}
