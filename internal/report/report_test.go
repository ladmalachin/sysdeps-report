package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ladmalachin/sysdeps-report/internal/sysdeps"
)

func TestWriteTextMarksMissing(t *testing.T) {
	deps := []sysdeps.Dependency{
		{Binary: "bin/app", Library: "libc.so.6", Resolved: "/lib/libc.so.6"},
		{Binary: "bin/app", Library: "libz.so.1", Missing: true},
	}
	var buffer bytes.Buffer
	if err := WriteText(&buffer, deps); err != nil {
		t.Fatalf("WriteText returned %v", err)
	}
	out := buffer.String()
	if !strings.Contains(out, "missing") {
		t.Fatalf("table does not flag the missing library: %q", out)
	}
	if !strings.Contains(out, "ok") {
		t.Fatalf("table does not mark the resolved library: %q", out)
	}
}

func TestWriteJSONEmptySlice(t *testing.T) {
	var buffer bytes.Buffer
	if err := WriteJSON(&buffer, nil); err != nil {
		t.Fatalf("WriteJSON returned %v", err)
	}
	if strings.TrimSpace(buffer.String()) != "[]" {
		t.Fatalf("WriteJSON produced %q for no dependencies", buffer.String())
	}
}
