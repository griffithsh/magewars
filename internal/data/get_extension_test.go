package data

import "testing"

func TestGetExt(t *testing.T) {
	tests := []struct {
		filename string
		want     string
	}{
		{"mage.png", ".png"},
		{"mage.aseprite.json", ".aseprite.json"},
		{"magewars.data/mage.png", ".png"},
		{"v1.2/sprites/hero.anim.csv", ".anim.csv"},
		{"./hero.png", ".png"},
		{"dir.v1/.gitkeep", ".gitkeep"},
		{"dir.v1/README", ""},
		{"", ""},
		{".", ""},
		{"..", ""},
	}

	for _, tc := range tests {
		got := getExt(tc.filename)
		if got != tc.want {
			t.Errorf("getExt(%q) = %q, want %q", tc.filename, got, tc.want)
		}
	}
}
