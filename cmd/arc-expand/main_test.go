package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	for _, tc := range []struct{ dir, src, want string }{
		{"", "uses: arc/python-check", "python:3.12"},
		{"../../examples/library", "uses: arc/github-node\nwith:\n  node: '22'", "node-version: '22'"},
		{"", "jobs: {}\n", "jobs: {}\n"},
	} {
		var buf bytes.Buffer
		if err := render(strings.NewReader(tc.src), &buf, tc.dir); err != nil || !strings.Contains(buf.String(), tc.want) {
			t.Fatalf("%v: %s", err, buf.String())
		}
	}
	var buf bytes.Buffer
	if err := render(strings.NewReader("uses: arc/missing"), &buf, ""); err == nil || buf.Len() != 0 {
		t.Fatal("expected error without output")
	}
}
