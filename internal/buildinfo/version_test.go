package buildinfo

import (
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	if got := Resolve("v3.0.0-rc.1"); got != "v3.0.0-rc.1" {
		t.Fatalf("injected version changed: %q", got)
	}
	if got := Resolve(""); !strings.HasPrefix(got, "v3.1.0-dev") {
		t.Fatalf("plain build needs the current development version: %q", got)
	}
}
