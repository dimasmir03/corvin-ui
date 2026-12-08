package version

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledPrefersEmbeddedVersion(t *testing.T) {
	previous := BuildVersion
	t.Cleanup(func() { BuildVersion = previous })
	BuildVersion = "v1.3.0"
	if got := Installed("missing"); got != "v1.3.0" {
		t.Fatalf("Installed() = %q", got)
	}
}

func TestInstalledFallsBackToVersionFile(t *testing.T) {
	previous := BuildVersion
	t.Cleanup(func() { BuildVersion = previous })
	BuildVersion = "dev"
	path := filepath.Join(t.TempDir(), "VERSION")
	if err := os.WriteFile(path, []byte("v1.2.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Installed(path); got != "v1.2.0" {
		t.Fatalf("Installed() = %q", got)
	}
}
