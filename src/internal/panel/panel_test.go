package panel

import "testing"

func TestProfiles(t *testing.T) {
	cases := []struct {
		input, id     string
		w, h          int
		color, export bool
	}{
		{"KPW6", "pw6", 1272, 1696, false, false},
		{"KPW5", "pw5", 1236, 1648, false, false},
		{"2022", "k11", 1072, 1448, false, false},
		{"2024", "k11", 1072, 1448, false, false},
		{"2026", "k12", 1072, 1448, false, false},
		{"KO3", "ko3", 1264, 1680, false, false},
		{"KPW4", "pw4", 1072, 1448, false, false},
		{"KC1", "kc", 1272, 1696, true, false},
		{"KC2", "kc2", 1272, 1696, true, false},
		{"KPW3", "pw3", 1072, 1448, false, true},
		{"KV", "kv", 1072, 1448, false, true},
		{"KPW2", "pw2", 758, 1024, false, true},
		{"KPW1", "pw1", 758, 1024, false, true},
	}
	seen := map[string]bool{}
	for _, v := range cases {
		p, ok := Lookup(v.input)
		if !ok || p.ID != v.id || p.Width != v.w || p.Height != v.h || p.Color != v.color || p.ExportOnly != v.export {
			t.Errorf("%s: %+v", v.input, p)
		}
		seen[p.ID] = true
		if !p.ExportOnly {
			geo, ok := Match(v.h, v.w)
			if !ok || geo != (Size{v.w, v.h}) {
				t.Errorf("cannot map %s", v.input)
			}
		}
	}
	if len(seen) != len(Profiles) {
		t.Fatal("missing or duplicate preset")
	}
	for _, name := range []string{"kpw", "kc3", "kvc", "ko2", "scribe", ""} {
		if _, ok := Lookup(name); ok {
			t.Fatal("unexpected model", name)
		}
	}
	if _, ok := Match(758, 1024); ok {
		t.Fatal("export-only viewport admitted")
	}
}
