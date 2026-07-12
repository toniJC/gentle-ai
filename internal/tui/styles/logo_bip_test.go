package styles

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestGradientColorsUseBIPPalette verifies the welcome-screen banner
// gradient (design v2 §8 / spec R4) renders with the BIP navy/red/grey
// palette instead of the upstream Rose Pine neon-rose gradient.
func TestGradientColorsUseBIPPalette(t *testing.T) {
	want := []lipgloss.Color{
		ColorBIPNavy,
		ColorBIPGreyMedium,
		ColorBIPGreyLight,
		ColorBIPRed,
	}
	if !reflect.DeepEqual(gradientColors, want) {
		t.Errorf("gradientColors = %v, want %v", gradientColors, want)
	}
}

// TestRenderLogoIsNonEmpty is a smoke check that RenderLogo still produces
// output after the palette swap (no accidental empty logoLines regression).
func TestRenderLogoIsNonEmpty(t *testing.T) {
	if RenderLogo() == "" {
		t.Error("RenderLogo() returned empty string")
	}
}
