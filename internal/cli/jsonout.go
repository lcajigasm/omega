package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/lcajigasm/omega/internal/display"
	"github.com/lcajigasm/omega/internal/secrets"
)

// Scrub individual strings, never the serialized document. A token that
// spans two fields must not consume the JSON delimiters between them.
func writeJSON(w io.Writer, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber() // keep exact byte counts, timestamps and large integer IDs
	var data any
	if err = d.Decode(&data); err != nil {
		return err
	}
	data, err = sanitizeJSON(data)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func sanitizeJSON(v any) (any, error) {
	switch x := v.(type) {
	case string:
		return secrets.Scrub(display.SafeText(x)), nil
	case []any:
		for i, elem := range x {
			value, err := sanitizeJSON(elem)
			if err != nil {
				return nil, err
			}
			x[i] = value
		}
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, elem := range x {
			key := secrets.Scrub(display.SafeText(k))
			if _, ok := out[key]; ok {
				return nil, fmt.Errorf("duplicate JSON field after redaction")
			}
			value, err := sanitizeJSON(elem)
			if err != nil {
				return nil, err
			}
			out[key] = value
		}
		return out, nil
	}
	return v, nil
}
