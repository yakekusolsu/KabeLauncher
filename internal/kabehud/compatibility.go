package kabehud

import "strings"

// SupportedGameVersion is the only Windows x64 GDK version whose Mojang sample
// UI definitions have been inspected for this pack. Runtime validation is
// still required before widening this list.
const SupportedGameVersion = "1.26.60.5"

func Supports(gameVersion, packageType string) bool {
	return strings.TrimSpace(gameVersion) == SupportedGameVersion && strings.EqualFold(strings.TrimSpace(packageType), "gdk")
}
