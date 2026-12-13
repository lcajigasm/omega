// Package stepsign signs a community step with HMAC-SHA256.
// The signed bytes are the id, a newline and the command. The signature
// itself is not part of them. The key stays in a file the user keeps;
// this package does not ship one.
package stepsign

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// Payload is what Sign and Verify cover.
func Payload(id, command string) []byte {
	return []byte(id + "\n" + command)
}

// Sign returns the hex HMAC of Payload. A key that is only whitespace
// signs nothing useful; callers should refuse it.
func Sign(key []byte, id, command string) string {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write(Payload(id, command))
	return hex.EncodeToString(m.Sum(nil))
}

// Verify reports whether sig is the hex HMAC of Payload for key.
// A mismatch and a malformed sig are both false.
func Verify(key []byte, id, command, sig string) bool {
	want := Sign(key, id, command)
	got := strings.TrimSpace(sig)
	if len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
