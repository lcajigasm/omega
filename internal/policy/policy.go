// Package policy reads the organization policy (~/.config/omega/policy.toml).
// It adds denials on top of internal/safety; it never permits a command
// safety already blocks.
package policy

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// FileName is the policy file inside the omega config directory.
const FileName = "policy.toml"

// Path is policy.toml inside a config directory from config.Dir.
func Path(configDir string) string {
	return filepath.Join(configDir, FileName)
}

// Policy is the organization policy. An empty file denies nothing and
// allows every step. hmac_key is never committed; tests generate one.
type Policy struct {
	DenySubstrings      []string `toml:"deny_substrings,omitempty"`
	AllowSteps          []string `toml:"allow_steps,omitempty"`
	RequireBlueprintSig bool     `toml:"require_blueprint_sig,omitempty"`
	HMACKey             string   `toml:"hmac_key,omitempty"`
	Ed25519Pub          string   `toml:"ed25519_pub,omitempty"`
}

// Load reads policy.toml. A missing file is an empty policy.
func Load(path string) (*Policy, error) {
	p := &Policy{}
	if _, err := toml.DecodeFile(path, p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return p, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return p, nil
}

// DeniesCommand reports whether command contains a deny_substrings entry.
// An empty substring denies nothing.
func (p *Policy) DeniesCommand(command string) bool {
	if p == nil {
		return false
	}
	for _, s := range p.DenySubstrings {
		if s != "" && strings.Contains(command, s) {
			return true
		}
	}
	return false
}

// AllowsStep reports whether a step may run. An empty allow_steps list
// allows every step. A non-empty list allows only the ids it names.
func (p *Policy) AllowsStep(id string) bool {
	if p == nil {
		return true
	}
	var allow []string
	for _, s := range p.AllowSteps {
		if s = strings.TrimSpace(s); s != "" {
			allow = append(allow, s)
		}
	}
	if len(allow) == 0 {
		return true
	}
	for _, s := range allow {
		if s == id {
			return true
		}
	}
	return false
}

// HMACConfigured reports whether an HMAC key is set. The key itself is not shown.
func (p *Policy) HMACConfigured() bool {
	return p != nil && strings.TrimSpace(p.HMACKey) != ""
}

// VerifyBlueprint checks a blueprint file when require_blueprint_sig is set.
// The signature is the sidecar path+".sig": "hmac-sha256 <hex>" or
// "ed25519 <base64>". HMAC-SHA256 is used when hmac_key is set; otherwise
// an ed25519 public key in ed25519_pub is used. When the flag is false,
// the file is not required.
func (p *Policy) VerifyBlueprint(path string) error {
	if p == nil || !p.RequireBlueprintSig {
		return nil
	}
	key := strings.TrimSpace(p.HMACKey)
	pub := strings.TrimSpace(p.Ed25519Pub)
	if key == "" && pub == "" {
		return errors.New("require_blueprint_sig is set but policy has no hmac_key or ed25519_pub")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("blueprint: %w", err)
	}
	sigText, err := os.ReadFile(path + ".sig")
	if err != nil {
		return fmt.Errorf("blueprint signature: %w", err)
	}
	kind, rest, ok := strings.Cut(strings.TrimSpace(string(sigText)), " ")
	if !ok || rest == "" {
		return errors.New("blueprint signature must be \"hmac-sha256 <hex>\" or \"ed25519 <base64>\"")
	}
	if key != "" {
		if kind != "hmac-sha256" {
			return errors.New("expected an hmac-sha256 signature")
		}
		mac, err := hex.DecodeString(strings.TrimSpace(rest))
		if err != nil {
			return fmt.Errorf("blueprint signature: %w", err)
		}
		sum := hmac.New(sha256.New, []byte(key))
		sum.Write(body)
		if !hmac.Equal(mac, sum.Sum(nil)) {
			return errors.New("blueprint HMAC signature does not match")
		}
		return nil
	}
	if kind != "ed25519" {
		return errors.New("expected an ed25519 signature")
	}
	rawPub, err := base64.StdEncoding.DecodeString(pub)
	if err != nil || len(rawPub) != ed25519.PublicKeySize {
		return errors.New("ed25519_pub is not a base64-encoded public key")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(rest))
	if err != nil {
		return fmt.Errorf("blueprint signature: %w", err)
	}
	if !ed25519.Verify(ed25519.PublicKey(rawPub), body, sig) {
		return errors.New("blueprint ed25519 signature does not match")
	}
	return nil
}

// HMACSignature is the sidecar text for body signed with key.
func HMACSignature(key string, body []byte) string {
	sum := hmac.New(sha256.New, []byte(key))
	sum.Write(body)
	return "hmac-sha256 " + hex.EncodeToString(sum.Sum(nil)) + "\n"
}
