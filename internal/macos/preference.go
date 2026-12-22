package macos

import (
	"crypto/sha256"
	"fmt"
)

// Both the CLI and the agent execute Change commands. Keep the management
// check in the command so even a saved plan rechecks the live profile.
func preference(c Change, domain, key string) Change {
	c.Domain, c.Key = domain, key
	script := "ObjC.import('Foundation');function run(a){return $.NSUserDefaults.alloc.initWithSuiteName(a[0]).objectIsForcedForKeyInDomain(a[1],a[0]) ? 'managed' : 'free'}"
	guard := "[ \"$(/usr/bin/osascript -l JavaScript -e " + shellQuote(script) + " -- " + shellQuote(domain) + " " + shellQuote(key) + ")\" = free ] || { echo 'Managed or unreadable preference' >&2; exit 1; }; "
	c.Command = guard + c.Command
	if c.Undo != "" {
		c.Undo = guard + c.Undo
	}
	return c
}

func (h Hotkey) guarded(c Change) Change {
	if h.sysID != 0 {
		c.Subkey = fmt.Sprint(h.sysID)
		return preference(c, "com.apple.symbolichotkeys", "AppleSymbolicHotKeys")
	}
	return preference(c, h.domain, h.prefKey)
}

func protectUndo(c Change) (Change, error) {
	if c.Domain == "" || c.Undo == "" {
		return c, nil
	}
	read := "/usr/bin/defaults read " + shellQuote(c.Domain) + " " + shellQuote(c.Key)
	var data []byte
	var err error
	if c.Subkey != "" {
		read = "/usr/bin/defaults export " + shellQuote(c.Domain) + " - | /usr/bin/plutil -extract " + shellQuote(c.Key+"."+c.Subkey) + " xml1 -o - -"
		data, err = Output("/bin/sh", "-c", read)
	} else {
		data, err = Output("/usr/bin/defaults", "read", c.Domain, c.Key)
	}
	if err != nil {
		return c, fmt.Errorf("cannot verify preference after change: %w", err)
	}
	c.Undo = fmt.Sprintf("[ \"$(%s | /usr/bin/shasum -a 256)\" = '%x  -' ] || { echo 'Preference changed since apply; keeping current value' >&2; exit 1; }; ", read, sha256.Sum256(data)) + c.Undo
	return c, nil
}
