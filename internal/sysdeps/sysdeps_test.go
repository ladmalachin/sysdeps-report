package sysdeps

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveFindsFirstMatch(t *testing.T) {
	resolver := Resolver{Exists: func(path string) bool {
		return path == filepath.Join("/opt/lib", "libz.so.1") || path == filepath.Join("/usr/lib", "libz.so.1")
	}}
	got := resolver.Resolve("libz.so.1", []string{"/lib", "/opt/lib", "/usr/lib"})
	want := filepath.Join("/opt/lib", "libz.so.1")
	if got != want {
		t.Fatalf("Resolve returned %q, want %q", got, want)
	}
}

func TestResolveReportsMissing(t *testing.T) {
	resolver := Resolver{Exists: func(string) bool { return false }}
	if got := resolver.Resolve("libssl.so.3", []string{"/lib"}); got != "" {
		t.Fatalf("Resolve returned %q, want empty", got)
	}
}

func TestResolveAbsoluteName(t *testing.T) {
	resolver := Resolver{Exists: func(path string) bool { return path == "/opt/lib/libfoo.so" }}
	if got := resolver.Resolve("/opt/lib/libfoo.so", nil); got != "/opt/lib/libfoo.so" {
		t.Fatalf("Resolve returned %q for absolute name", got)
	}
}

func TestNeededOnCurrentBinary(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Skipf("no executable path: %v", err)
	}
	libs, err := Needed(executable)
	if err != nil {
		t.Skipf("executable is not readable as ELF: %v", err)
	}
	for _, lib := range libs {
		if lib == "" {
			t.Fatal("empty library name returned")
		}
	}
}
