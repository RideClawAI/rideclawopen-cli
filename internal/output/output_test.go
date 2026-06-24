package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPrintJSONFormatsRawMessage(t *testing.T) {
	var out bytes.Buffer
	raw := json.RawMessage(`{"name":"RideClaw","count":2}`)

	if err := Print(&out, raw, "json"); err != nil {
		t.Fatalf("Print() error = %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "\"name\": \"RideClaw\"") {
		t.Fatalf("json output = %q", got)
	}
}

func TestPrintYAMLFormatsRawMessage(t *testing.T) {
	var out bytes.Buffer
	raw := json.RawMessage(`{"name":"RideClaw","count":2}`)

	if err := Print(&out, raw, "yaml"); err != nil {
		t.Fatalf("Print() error = %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "name: RideClaw") || !strings.Contains(got, "count: 2") {
		t.Fatalf("yaml output = %q", got)
	}
}

func TestPrintRejectsUnsupportedFormat(t *testing.T) {
	var out bytes.Buffer

	if err := Print(&out, map[string]string{"ok": "yes"}, "xml"); err == nil {
		t.Fatal("Print() error = nil, want unsupported format error")
	}
}
