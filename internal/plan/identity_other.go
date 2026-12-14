//go:build !unix && !windows

package plan

import (
	"errors"
	"os"
)

func identity(string, os.FileInfo) (string, error) {
	return "", errors.New("filesystem identity unavailable on this platform")
}
