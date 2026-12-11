//go:build !darwin && !linux

package sudo

import (
	"net"
	"os"
	"runtime"
)

// On the systems omega is not released for there is no check of who asks.
func peerPID(*net.UnixConn) (int, bool) { return 0, false }

// startedBySudo is false on platforms where we cannot verify the caller,
// so the bridge refuses to serve passwords to unknown processes. Windows
// users get a clear diagnostic; WSL/Cygwin/MSYS2 users with real sudo
// can override by setting OMEGA_SUDO_PEER_OK=1.
func startedBySudo(int) bool {
	if os.Getenv("OMEGA_SUDO_PEER_OK") != "" {
		return true
	}
	if runtime.GOOS == "windows" {
		// Windows has AF_UNIX sockets but no SO_PEERCRED.  The bridge
		// cannot tell if a connection comes from sudo or from any
		// process that knows the socket path, so refuse to start.
		return false
	}
	return false
}
