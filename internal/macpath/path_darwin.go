// Package macpath centralizes local-only reads and protected maintenance paths.
package macpath

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// SF_DATALESS is set on File Provider placeholders, even outside iCloud.
const dataless = unix.SF_DATALESS

func Local(path string, fi os.FileInfo) error {
	s := "/" + strings.ToLower(filepath.Clean(path))
	if strings.Contains(s+"/", "/library/cloudstorage/") || strings.Contains(s+"/", "/library/mobile documents/") || strings.HasSuffix(s, ".icloud") {
		return fmt.Errorf("cloud-managed item excluded: %q", path)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Flags&dataless != 0 {
		return fmt.Errorf("dataless item excluded: %q", path)
	}
	return nil
}

// Mutable is deliberately conservative. Closing Xcode does not prove that
// xcodebuild, swift or a simulator has stopped using the workspace.
func Mutable(path string) error {
	s := "/" + strings.ToLower(filepath.Clean(path)) + "/"
	for _, segment := range []string{"/deriveddata/", "/library/developer/xcode/archives/", "/library/developer/xcode/ios devicesupport/", "/library/developer/coresimulator/", "/library/keychains/", ".xcarchive/", ".dsym/", ".keychain-db/"} {
		if strings.Contains(s, segment) {
			return fmt.Errorf("protected macOS data, review manually: %q", path)
		}
	}
	return nil
}

// CheckTree validates ancestors once and refuses nested mount points, including
// provider directories reached through aliases. Never follow a leaf symlink.
func CheckTree(root string) error {
	parent, err := filepath.EvalSymlinks(filepath.Dir(root))
	if err != nil {
		return err
	}
	path := filepath.Join(parent, filepath.Base(root))
	var top os.FileInfo
	return filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if top == nil {
			top = fi
		}
		if err := SameVolume(top, fi); err != nil {
			return err
		}
		if err := Local(p, fi); err != nil {
			return err
		}
		return Mutable(p)
	})
}

func SameVolume(top, fi os.FileInfo) error {
	if top.Sys().(*syscall.Stat_t).Dev != fi.Sys().(*syscall.Stat_t).Dev {
		return fmt.Errorf("nested volume at %q", fi.Name())
	}
	return nil
}

// Revision captures the native status change time (which also changes on
// ACL or xattr edits). Check it after the rename, not before: the rename
// itself updates ctime. Hard links share ctime across names, so separate
// moves of aliases must not invalidate one another.
func Revision(fi os.FileInfo) string {
	st := fi.Sys().(*syscall.Stat_t)
	stamp := st.Ctimespec
	if !fi.IsDir() && st.Nlink > 1 {
		stamp = syscall.Timespec{}
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%d", st.Mode, st.Uid, st.Gid, st.Flags, stamp.Sec, stamp.Nsec)
}

// OpenLocal repeats the metadata check just before reading duplicate
// candidates. A provider can evict a file between discovery and hashing.
func OpenLocal(path string) (*os.File, error) {
	parent, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	path = filepath.Join(parent, filepath.Base(path))
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if err := Local(path, fi); err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("refusing non-regular file %q", path)
	}
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	current, err := f.Stat()
	if err != nil || !os.SameFile(fi, current) {
		f.Close()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("file replaced at %q", path)
	}
	return f, nil
}
