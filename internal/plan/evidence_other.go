//go:build !unix

package plan

import "os"

func ownership(info os.FileInfo) string { return "unknown" }
