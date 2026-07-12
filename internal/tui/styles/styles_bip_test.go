package styles

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/brand"
)

// TestBIPPaletteColorsMatchBrand verifies the additive BIP palette color
// vars in styles.go wrap the brand package's hex constants exactly (design
// v2 §8 / spec R4 — banner navy/red/grey values).
func TestBIPPaletteColorsMatchBrand(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"ColorBIPNavy", string(ColorBIPNavy), "#0C2340"},
		{"ColorBIPRed", string(ColorBIPRed), "#DA291C"},
		{"ColorBIPGreyLight", string(ColorBIPGreyLight), "#C8D0DA"},
		{"ColorBIPGreyMedium", string(ColorBIPGreyMedium), "#9DA7B3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}

// TestTaglineDelegatesToBrand verifies styles.Tagline routes through the
// single brand.Tagline chokepoint instead of a scattered literal (design v2
// §8 / spec R4: "BIP Agent — disciplina antes que velocidad. v{version}").
func TestTaglineDelegatesToBrand(t *testing.T) {
	tests := []string{"1.2.3", "0.0.1-dev"}
	for _, version := range tests {
		t.Run(version, func(t *testing.T) {
			want := brand.Tagline(version)
			if got := Tagline(version); got != want {
				t.Errorf("Tagline(%q) = %q, want %q (from brand.Tagline)", version, got, want)
			}
		})
	}
}
