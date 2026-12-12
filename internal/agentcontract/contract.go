// Package agentcontract version-stamps JSON payloads agents and MCP clients
// consume. Existing CLI --json shapes are unchanged; wrap them when you need a
// stable envelope (schema_version + kind + payload).
package agentcontract

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Version is the envelope schema; bump when required fields change.
const Version = 1

// Kinds of maintenance documents in the scan → plan → apply → restore flow.
const (
	KindScan    = "scan"
	KindPlan    = "plan"
	KindApply   = "apply"
	KindRestore = "restore"
)

// Envelope is the stable wire shape for agent integrations.
type Envelope struct {
	SchemaVersion int             `json:"schema_version"`
	Kind          string          `json:"kind"`
	Source        string          `json:"source,omitempty"`
	GeneratedAt   time.Time       `json:"generated_at"`
	Payload       json.RawMessage `json:"payload"`
}

// Wrap builds an envelope around an already-serializable payload value.
func Wrap(kind, source string, payload any) (Envelope, error) {
	if !validKind(kind) {
		return Envelope{}, fmt.Errorf("agentcontract: unknown kind %q", kind)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		SchemaVersion: Version,
		Kind:          kind,
		Source:        source,
		GeneratedAt:   time.Now().UTC().Truncate(time.Second),
		Payload:       raw,
	}, nil
}

// MarshalJSON returns indented envelope bytes (no secret scrubbing — callers
// scrub like the CLI writeJSON path when needed).
func Marshal(e Envelope) ([]byte, error) {
	if e.SchemaVersion == 0 {
		e.SchemaVersion = Version
	}
	return json.MarshalIndent(e, "", "  ")
}

// Parse unmarshals one envelope and checks schema_version and kind.
func Parse(data []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Envelope{}, err
	}
	if e.SchemaVersion != Version {
		return Envelope{}, fmt.Errorf("agentcontract: unsupported schema_version %d (want %d)", e.SchemaVersion, Version)
	}
	if !validKind(e.Kind) {
		return Envelope{}, fmt.Errorf("agentcontract: unknown kind %q", e.Kind)
	}
	if len(e.Payload) == 0 {
		return Envelope{}, errors.New("agentcontract: empty payload")
	}
	return e, nil
}

// DecodePayload unmarshals the envelope payload into dst.
func DecodePayload(e Envelope, dst any) error {
	return json.Unmarshal(e.Payload, dst)
}

func validKind(k string) bool {
	switch k {
	case KindScan, KindPlan, KindApply, KindRestore:
		return true
	}
	return false
}
