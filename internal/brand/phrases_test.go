package brand

import (
	"strings"
	"testing"
)

// TestStartupPhraseNonEmpty verifies the welcome-screen startup phrase (design
// v2 §8 / spec R4) is a non-empty single line. It must stay a stable constant
// so internal/tui Model.View() renders a deterministic height.
func TestStartupPhraseNonEmpty(t *testing.T) {
	if strings.TrimSpace(StartupPhrase) == "" {
		t.Fatal("StartupPhrase is empty, want a non-empty welcome line")
	}
	if strings.ContainsAny(StartupPhrase, "\n\r") {
		t.Fatalf("StartupPhrase contains a line break: %q; want a single line for stable welcome height", StartupPhrase)
	}
}
