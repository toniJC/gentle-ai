package screens

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// TestPersonaOptionsExcludeGentlemanBrandedPersonas pins the BIP white-label
// contract: the wizard's persona menu must never list the Gentleman-branded
// personas. This deliberately reverses the old
// TestPersonaOptionsIncludeGentlemanNeutralArtifacts contract.
func TestPersonaOptionsExcludeGentlemanBrandedPersonas(t *testing.T) {
	options := PersonaOptions()
	for _, option := range options {
		if option == model.PersonaGentleman {
			t.Fatalf("PersonaOptions() = %v, must not include %q", options, model.PersonaGentleman)
		}
		if option == model.PersonaGentlemanNeutralArtifacts {
			t.Fatalf("PersonaOptions() = %v, must not include %q", options, model.PersonaGentlemanNeutralArtifacts)
		}
	}
}

// TestRenderPersonaListsBipperNeutralCustomOnly pins the BIP white-label menu
// contract: only Bipper, Neutral, and Custom are selectable, and no
// Gentleman-branded copy leaks into the rendered screen.
func TestRenderPersonaListsBipperNeutralCustomOnly(t *testing.T) {
	out := RenderPersona(model.PersonaBipper, 0)

	for _, want := range []string{"bipper", "neutral", "custom"} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderPersona() missing %q; output:\n%s", want, out)
		}
	}
	if strings.Contains(strings.ToLower(out), "gentleman") {
		t.Fatalf("RenderPersona() must not render \"gentleman\" anywhere; output:\n%s", out)
	}
	if strings.Contains(out, "Your own Gentleman") {
		t.Fatalf("RenderPersona() subtitle must not say \"Your own Gentleman\"; output:\n%s", out)
	}
}
