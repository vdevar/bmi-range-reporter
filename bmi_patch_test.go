package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestImperialJSONOmitsMetricInputs(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--lb", "154.3", "--in", "68.9", "--json"}, &out)
	if code != 0 {
		t.Fatalf("run returned %d: %s", code, out.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	inputs, ok := payload["inputs"].(map[string]any)
	if !ok {
		t.Fatalf("inputs missing: %#v", payload)
	}
	if _, exists := inputs["kg"]; exists {
		t.Fatalf("metric field kg should be omitted: %#v", inputs)
	}
	if _, exists := inputs["cm"]; exists {
		t.Fatalf("metric field cm should be omitted: %#v", inputs)
	}
	if _, exists := inputs["lb"]; !exists {
		t.Fatalf("imperial field lb should be present: %#v", inputs)
	}
}
