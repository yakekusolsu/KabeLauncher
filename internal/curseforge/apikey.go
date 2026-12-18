// Package curseforge resolves the CurseForge API credentials used by the
// launcher's CurseForge client.
package curseforge

import (
	"os"
	"strings"
)

// APIKey reads the user-supplied CurseForge key. It is never compiled into
// the launcher or written to diagnostics.
func APIKey() string {
	return strings.TrimSpace(os.Getenv("CURSEFORGE_API_KEY"))
}
