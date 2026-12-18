package fabricbridge

import "encoding/json"

// CompatibleConfig checks settings before retaining them during an update.
func CompatibleConfig(oldData, newData []byte) bool {
	type item struct {
		Kind    string `json:"kind"`
		X       int    `json:"x"`
		Y       int    `json:"y"`
		Scale   int    `json:"scale"`
		Color   string `json:"color"`
		Enabled *bool  `json:"enabled"`
	}
	type config struct {
		SourceID string `json:"sourceId"`
		Features []item `json:"features"`
	}
	var old, new config
	if json.Unmarshal(oldData, &old) != nil || json.Unmarshal(newData, &new) != nil || old.SourceID == "" || old.SourceID != new.SourceID || len(old.Features) != len(new.Features) {
		return false
	}
	for i, f := range old.Features {
		if f.Kind != new.Features[i].Kind || f.X < 0 || f.X > 4096 || f.Y < 0 || f.Y > 4096 || f.Scale < 1 || f.Scale > 4 || !hexColor.MatchString(f.Color) {
			return false
		}
	}
	return true
}
