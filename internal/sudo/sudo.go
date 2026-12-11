// Package sudo lets commands run by omega use sudo without touching the
// terminal. Commands run in their own session with no controlling terminal,
// a small `sudo` wrapper is put first on their PATH, and it asks for the
// password through SUDO_ASKPASS, which reaches omega over a private Unix
// socket. omega asks the user in its own interface, checks the password with
// sudo and keeps it in memory for the rest of the run only.
package sudo

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lcajigasm/omega/internal/runner"
)

// AskFunc asks the user for the password. retry is true when the previous
// attempt was wrong. ok is false when the user cancels.
type AskFunc func(prompt string, retry bool) (password string, ok bool)

// Bridge serves password requests for one omega run.
type Bridge struct {
	dir      string
	ln       net.Listener
	ask      AskFunc
	mu       sync.Mutex
	password string
	refused  bool
}

const helperArg = "__askpass"

// wrapper strips the options that would stop sudo from asking (-n, -S) from
// sudo's own flags only, then forces the askpass helper with -A. It finds
// bash on the PATH (NixOS has no /bin/bash) and runs the real sudo at the
// path realSudo found, which is quoted in.
func wrapper(sudoPath string) string {
	return `#!/usr/bin/env bash
# omega: route sudo's password prompt to omega's interface.
opts=()
while [[ $# -gt 0 && "$1" == -* && "$1" != "--" ]]; do
  case "$1" in
    -n|--non-interactive|-S|--stdin) ;;
    -u|-g|-p|-C|-D|-h|-r|-t|-T|-U) opts+=("$1" "$2"); shift ;;
    *) opts+=("$1") ;;
  esac
  shift
done
exec ` + runner.ShellQuote(sudoPath) + ` -A "${opts[@]}" "$@"
`
}

// lookPath is exec.LookPath; tests replace it.
var lookPath = exec.LookPath

// realSudo is the sudo the wrapper runs: the one on the PATH (NixOS keeps
// it in /run/wrappers/bin), not another omega wrapper, else /usr/bin/sudo.
func realSudo() string {
	if p, err := lookPath("sudo"); err == nil {
		if abs, err := filepath.Abs(p); err == nil && !strings.Contains(abs, "omega-sudo-") {
			return abs
		}
	}
	return "/usr/bin/sudo"
}

// sudoPath returns the sudo binary path or "" when sudo is not on PATH.
// Used by Validate and Passwordless to fail fast on platforms without sudo.
func sudoPath() string {
	if p, err := lookPath("sudo"); err == nil {
		if abs, err := filepath.Abs(p); err == nil && !strings.Contains(abs, "omega-sudo-") {
			return abs
		}
	}
	return ""
}

// Start creates the wrapper, the askpass helper and the socket.
func Start(ask AskFunc, password string) (*Bridge, error) {
	dir, err := os.MkdirTemp("", "omega-sudo-")
	if err != nil {
		return nil, err
	}
	b := &Bridge{dir: dir, ask: ask, password: password}
	// A command can ask the helper for the password like sudo does and
	// print it. Whatever a command prints, the password is not shown.
	runner.Redact(password)
	sock := filepath.Join(dir, "askpass.sock")
	if b.ln, err = net.Listen("unix", sock); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		b.Close()
		return nil, err
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		b.Close()
		return nil, err
	}
	helper := fmt.Sprintf("#!/bin/sh\nOMEGA_ASKPASS_SOCK=%s exec %s %s \"$1\"\n", runner.ShellQuote(sock), runner.ShellQuote(exe), helperArg)
	if err := os.WriteFile(filepath.Join(dir, "askpass"), []byte(helper), 0o700); err != nil {
		b.Close()
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte(wrapper(realSudo())), 0o700); err != nil {
		b.Close()
		return nil, err
	}
	go b.serve()
	return b, nil
}

// Env is the environment commands need to use the bridge.
func (b *Bridge) Env() []string {
	return []string{"SUDO_ASKPASS=" + filepath.Join(b.dir, "askpass")}
}

// PathPrefix is the directory that must come first on the commands' PATH.
func (b *Bridge) PathPrefix() string { return filepath.Join(b.dir, "bin") }

// Close stops the bridge and removes its files.
func (b *Bridge) Close() {
	if b.ln != nil {
		b.ln.Close()
	}
	os.RemoveAll(b.dir)
}

func (b *Bridge) serve() {
	for {
		conn, err := b.ln.Accept()
		if err != nil {
			return
		}
		go b.handle(conn)
	}
}

// fromSudo reports whether a connection comes from the askpass helper as
// sudo started it. The helper's path is in every command's environment, so
// any command can run it; without this check it would print the password to
// whoever asked (`find "$TMPDIR" -name 'askp*' -exec {} x \; | rev`), or put
// omega's own password card in front of the user for a command that never
// called sudo. It is a variable so that the tests can stand in for sudo.
var fromSudo = func(conn net.Conn) bool {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return false
	}
	pid, ok := peerPID(uc)
	if !ok {
		return startedBySudo(0)
	}
	return startedBySudo(pid)
}

func (b *Bridge) handle(conn net.Conn) {
	defer conn.Close()
	if !fromSudo(conn) {
		return
	}
	prompt, _ := bufio.NewReader(conn).ReadString('\n')
	prompt = strings.TrimSpace(prompt)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.password == "" && !b.refused {
		for attempt := 0; attempt < 3; attempt++ {
			pw, ok := b.ask(prompt, attempt > 0)
			if !ok {
				break
			}
			if Validate(pw) {
				b.password = pw
				runner.Redact(pw)
				break
			}
		}
		// Without a valid password, do not ask again in this run: tools probe
		// sudo repeatedly and the user already said no.
		b.refused = b.password == ""
	}
	if b.password != "" {
		fmt.Fprintln(conn, b.password)
	}
}

// Validate checks a password with sudo itself, ignoring any cached ticket.
// Returns false when sudo is not available (e.g. Windows).
func Validate(password string) bool {
	path := sudoPath()
	if path == "" {
		return false
	}
	cmd := exec.Command(path, "-S", "-k", "-v", "-p", "")
	cmd.Stdin = strings.NewReader(password + "\n")
	setSession(cmd)
	return cmd.Run() == nil
}

// Passwordless reports whether sudo runs without a password here (NOPASSWD),
// ignoring any cached ticket, so omega does not ask for one it never needs.
// Returns false when sudo is not available (e.g. Windows).
func Passwordless() bool {
	path := sudoPath()
	if path == "" {
		return false
	}
	cmd := exec.Command(path, "-n", "-k", "true")
	setSession(cmd)
	return cmd.Run() == nil
}

// IsHelper reports whether the process was started as the askpass helper.
func IsHelper(args []string) bool { return len(args) > 1 && args[1] == helperArg }

// RunHelper is the askpass program: it forwards the prompt to omega and
// prints the password sudo should use. It exits non-zero when there is none.
func RunHelper(args []string) int {
	conn, err := net.Dial("unix", os.Getenv("OMEGA_ASKPASS_SOCK"))
	if err != nil {
		return 1
	}
	defer conn.Close()
	prompt := "Password:"
	if len(args) > 2 {
		prompt = args[2]
	}
	fmt.Fprintln(conn, prompt)
	pw, _ := bufio.NewReader(conn).ReadString('\n')
	pw = strings.TrimRight(pw, "\n")
	if pw == "" {
		return 1
	}
	fmt.Println(pw)
	return 0
}
