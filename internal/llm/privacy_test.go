package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExportText(t *testing.T) {
	raw := `{"token":"private123","path":"C:\\Users\\private123\\docs","url":"https://user:private123@example.com","text":"Bearer private123 /home/private123/data /Users/private123/docs"}`
	got := ExportText(raw)
	if !json.Valid([]byte(got)) || strings.Contains(got, "private123") || !strings.Contains(got, "example.com") {
		t.Fatal(got)
	}
}
