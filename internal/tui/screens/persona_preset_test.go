package screens

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

func TestRenderPersonaClarifiesCustomKeepsExistingPersona(t *testing.T) {
	out := RenderPersona(model.PersonaCustom, 2)

	if !strings.Contains(out, "custom") {
		t.Fatalf("RenderPersona missing custom option; output:\n%s", out)
	}
	if !strings.Contains(out, "Do not install a managed persona; choose themes/logo on the next screens") {
		t.Fatalf("RenderPersona missing custom persona clarification; output:\n%s", out)
	}
	if strings.Contains(out, "Bring your own persona instructions") {
		t.Fatalf("RenderPersona still shows old custom persona wording; output:\n%s", out)
	}
}

// TestPersonaOptionsIncludesBipper pins T4.3: PersonaBipper must be part of the
// closed-list wizard options, selectable alongside the existing personas.
func TestPersonaOptionsIncludesBipper(t *testing.T) {
	found := false
	for _, p := range PersonaOptions() {
		if p == model.PersonaBipper {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("PersonaOptions() = %v, want it to include %q", PersonaOptions(), model.PersonaBipper)
	}
}

// TestRenderPersonaShowsBipperOption pins T4.3: the TUI wizard must render
// "Bipper" as a selectable option with a non-empty description.
func TestRenderPersonaShowsBipperOption(t *testing.T) {
	out := RenderPersona(model.PersonaBipper, 0)

	if !strings.Contains(out, "bipper") {
		t.Fatalf("RenderPersona missing bipper option; output:\n%s", out)
	}
	if personaDescriptions[model.PersonaBipper] == "" {
		t.Fatal("personaDescriptions missing entry for PersonaBipper")
	}
	if !strings.Contains(out, personaDescriptions[model.PersonaBipper]) {
		t.Fatalf("RenderPersona missing Bipper description; output:\n%s", out)
	}
}

func TestRenderPresetClarifiesCustomManualSelection(t *testing.T) {
	out := RenderPreset(model.PresetCustom, 3)

	if !strings.Contains(out, "Choose each component manually") {
		t.Fatalf("RenderPreset missing custom preset clarification; output:\n%s", out)
	}
	if strings.Contains(out, "Pick individual components yourself") {
		t.Fatalf("RenderPreset still shows old custom preset wording; output:\n%s", out)
	}
}
