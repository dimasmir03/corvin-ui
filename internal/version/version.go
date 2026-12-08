package version

import (
	"os"
	"strings"
)

// BuildVersion is replaced by the release workflow through -ldflags.
var BuildVersion = "dev"

// Installed returns the version embedded in the binary. The version file is
// retained as a fallback for development and installations made by older releases.
func Installed(versionFile string) string {
	if value := strings.TrimSpace(BuildVersion); value != "" && value != "dev" {
		return value
	}
	if raw, err := os.ReadFile(versionFile); err == nil {
		if value := strings.TrimSpace(string(raw)); value != "" {
			return value
		}
	}
	return "dev"
}
