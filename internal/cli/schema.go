package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

// Versioned JSON documents for scripts. Each one is an object that names
// its schema ("omega.<kind>") and carries schema_version. A version only
// grows when a field is removed, renamed or changes meaning; new optional
// fields keep it. The schemas are published in docs/schemas.
//
// Lists keep their historical shape (a bare JSON array, `[]` when empty):
// `omega restore --json`, `history --compare` and `history --anonymous`
// are not wrapped, so existing jq filters keep working.
const (
	schemaReport  = "report"
	schemaPlan    = "plan"
	schemaHistory = "history"
)

var schemaVersions = map[string]int{
	schemaReport:  1,
	schemaPlan:    1,
	schemaHistory: 1,
}

// writeVersionedJSON writes v, which must serialize to a JSON object, with
// "schema" and "schema_version" added beside its own fields.
func writeVersionedJSON(w io.Writer, kind string, v any) error {
	version, ok := schemaVersions[kind]
	if !ok {
		return fmt.Errorf("unknown JSON schema %q", kind)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil || doc == nil {
		return fmt.Errorf("%s document is not a JSON object", kind)
	}
	for _, key := range []string{"schema", "schema_version"} {
		if _, taken := doc[key]; taken {
			return fmt.Errorf("%s document already has %q", kind, key)
		}
	}
	doc["schema"], _ = json.Marshal("omega." + kind)
	doc["schema_version"], _ = json.Marshal(version)
	return writeJSON(w, doc)
}
