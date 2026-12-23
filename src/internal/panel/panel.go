// Package panel keeps image-export presets separate from the reader's viewports.
package panel

import "strings"

// Profile is a desktop export choice. Multiple models share the same geometry.
// An export preset alone is never evidence that a reader can run the plugin.
type Profile struct {
	ID, Name          string
	Width, Height     int
	Color, ExportOnly bool
}

// Preserve the first three menu numbers and the original directory names.
var Profiles = [...]Profile{
	{ID: "pw6", Name: "KPW6 · Paperwhite 6", Width: 1272, Height: 1696},
	{ID: "pw5", Name: "KPW5 · Paperwhite 5", Width: 1236, Height: 1648},
	{ID: "k11", Name: "青春版 2022 / 2024 · Kindle 11", Width: 1072, Height: 1448},
	{ID: "k12", Name: "青春版 2026 · Kindle 16 GB", Width: 1072, Height: 1448},
	{ID: "ko3", Name: "KO3 · Oasis 3 (2019)", Width: 1264, Height: 1680},
	{ID: "pw4", Name: "KPW4 · Paperwhite 4 (2018)", Width: 1072, Height: 1448},
	{ID: "kc", Name: "KC · Colorsoft 7 英寸 (2024 / 2025)", Width: 1272, Height: 1696, Color: true},
	{ID: "kc2", Name: "KC2 · Colorsoft 7 英寸 (2026)", Width: 1272, Height: 1696, Color: true},
	{ID: "pw3", Name: "KPW3 · Paperwhite 3", Width: 1072, Height: 1448, ExportOnly: true},
	{ID: "kv", Name: "KV · Voyage", Width: 1072, Height: 1448, ExportOnly: true},
	{ID: "pw2", Name: "KPW2 · Paperwhite 2", Width: 758, Height: 1024, ExportOnly: true},
	{ID: "pw1", Name: "KPW1 · Paperwhite 初代", Width: 758, Height: 1024, ExportOnly: true},
}

func Lookup(id string) (Profile, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	switch id {
	case "k2022", "2022", "k2024", "2024":
		id = "k11"
	case "k2026", "2026":
		id = "k12"
	case "kc1", "colorsoft":
		id = "kc"
	case "voyage":
		id = "kv"
	case "oasis3":
		id = "ko3"
	}
	if strings.HasPrefix(id, "kpw") {
		id = id[1:]
	}
	for _, p := range Profiles {
		if id == p.ID {
			return p, true
		}
	}
	return Profile{}, false
}

type Size struct{ Width, Height int }

// Match returns only a portrait pixel size, never a guessed hardware model.
// The firmware and plugin checks are independent of display geometry.
func Match(w, h int) (Size, bool) {
	s := Size{min(w, h), max(w, h)}
	for _, p := range Profiles {
		if !p.ExportOnly && p.Width == s.Width && p.Height == s.Height {
			return s, true
		}
	}
	return Size{}, false
}
