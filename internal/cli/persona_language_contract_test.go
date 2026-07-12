package cli

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

func TestNormalizePersonaAcceptsGentlemanNeutralArtifacts(t *testing.T) {
	got, err := normalizePersona("gentleman-neutral-artifacts")
	if err != nil {
		t.Fatalf("normalizePersona() error = %v", err)
	}
	if got != model.PersonaGentlemanNeutralArtifacts {
		t.Fatalf("normalizePersona() = %q, want %q", got, model.PersonaGentlemanNeutralArtifacts)
	}
}

// TestNormalizePersonaAcceptsBipper pins T4.2: CLI `--persona bipper` must be
// accepted by the closed-list validation switch, not rejected as unsupported.
func TestNormalizePersonaAcceptsBipper(t *testing.T) {
	got, err := normalizePersona("bipper")
	if err != nil {
		t.Fatalf("normalizePersona() error = %v", err)
	}
	if got != model.PersonaBipper {
		t.Fatalf("normalizePersona() = %q, want %q", got, model.PersonaBipper)
	}
}
