package styles

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestBannerArtIsAligned verifies the "BIP AGENT" banner halves have equal,
// non-zero row counts so they render cleanly side by side (spec R4).
func TestBannerArtIsAligned(t *testing.T) {
	if len(bipArt) == 0 {
		t.Fatal("bipArt is empty")
	}
	if len(bipArt) != len(agentArt) {
		t.Fatalf("banner halves misaligned: len(bipArt)=%d len(agentArt)=%d", len(bipArt), len(agentArt))
	}
}

// TestRenderLogoUsesBIPTwoTonePalette verifies the welcome-screen banner
// renders "BIP" in the BIP navy primary and "AGENT" in the BIP red accent
// (design v2 §8 / spec R4) instead of the upstream single-color rose art.
func TestRenderLogoUsesBIPTwoTonePalette(t *testing.T) {
	out := RenderLogo()

	navySeq := lipgloss.NewStyle().Foreground(ColorBIPNavyBright).Render(bipArt[0])
	redSeq := lipgloss.NewStyle().Foreground(ColorBIPRed).Render(agentArt[0])

	if !strings.Contains(out, navySeq) {
		t.Error("RenderLogo() does not render the BIP half in BIP navy")
	}
	if !strings.Contains(out, redSeq) {
		t.Error("RenderLogo() does not render the AGENT half in BIP red")
	}
}

// TestRenderLogoIsNonEmpty is a smoke check that RenderLogo still produces
// output (no accidental empty-banner regression).
func TestRenderLogoIsNonEmpty(t *testing.T) {
	if RenderLogo() == "" {
		t.Error("RenderLogo() returned empty string")
	}
}
