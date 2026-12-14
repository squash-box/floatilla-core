package buildinfo

import "testing"

func TestVersionIsNeverEmpty(t *testing.T) {
	if got := Version(); got == "" {
		t.Fatal("Version() returned an empty string")
	}
}

func TestVersionPrefersLinkerValue(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "v2.0.0-test"
	if got := Version(); got != "v2.0.0-test" {
		t.Fatalf("Version() = %q, want %q", got, "v2.0.0-test")
	}
}
