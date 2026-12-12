//go:build windows

package winadmin

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"

	"github.com/lcajigasm/omega/internal/i18n"
)

// Elevated reports whether this process has the built-in Administrators role.
func Elevated() bool {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	sid, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false
	}
	member, err := token.IsMember(sid)
	return err == nil && member
}

// EnsureElevated relaunches this process with UAC when want is true and the
// process is not already elevated. The parent exits after a successful launch.
func EnsureElevated(want bool) error {
	if !want {
		return nil
	}
	if Elevated() {
		return nil
	}
	fmt.Fprintln(os.Stderr, i18n.T("winadmin.relaunch"))
	if err := RelaunchElevated(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}

// RelaunchElevated starts a copy of this program with the runas verb.
func RelaunchElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb := "runas"
	cwd, _ := os.Getwd()
	params := windowsCmdLine(os.Args[1:])
	err = windows.ShellExecute(0, windows.StringToUTF16Ptr(verb), windows.StringToUTF16Ptr(exe),
		windows.StringToUTF16Ptr(params), windows.StringToUTF16Ptr(cwd), windows.SW_SHOW)
	if err != nil {
		if errno, ok := err.(windows.Errno); ok && errno == 1223 { // ERROR_CANCELLED_BY_USER
			return fmt.Errorf("%s", i18n.T("winadmin.uac_denied"))
		}
		return fmt.Errorf("%s", i18n.T("winadmin.uac_failed", err))
	}
	return nil
}

func windowsCmdLine(args []string) string {
	if len(args) == 0 {
		return ""
	}
	var b strings.Builder
	for i, a := range args {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(windows.EscapeArg(a))
	}
	return b.String()
}
