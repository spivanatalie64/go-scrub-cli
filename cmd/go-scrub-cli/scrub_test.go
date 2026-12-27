package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func loadFixture(t *testing.T, name string) interface{} {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("parsing fixture %s: %v", name, err)
	}
	return v
}

func marshal(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshalling: %v", err)
	}
	return string(b)
}

func TestScrubReplacesNamedStringFieldsAtAnyDepth(t *testing.T) {
	v := loadFixture(t, "testdata/input.json")
	scrub(v, map[string]bool{"token": true}, "********")
	got := marshal(t, v)
	want, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatalf("reading expected: %v", err)
	}
	if got != string(want) {
		t.Errorf("scrubbed output mismatch:\ngot:\n%s\nwant:\n%s", got, string(want))
	}
}

func TestScrubLeavesNonMatchingKeysAndNonStringsUntouched(t *testing.T) {
	v := loadFixture(t, "testdata/input.json")
	scrub(v, map[string]bool{"nonexistent": true}, "********")
	if !strings.Contains(marshal(t, v), `"name":"alice"`) {
		t.Errorf("non-matching keys should be preserved: %s", marshal(t, v))
	}
	if !strings.Contains(marshal(t, v), `"roles":["admin","user"]`) {
		t.Errorf("arrays and non-string values should be untouched: %s", marshal(t, v))
	}
}
