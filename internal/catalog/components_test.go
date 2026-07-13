package catalog

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// TestMVPComponentsIncludesBIPPlan pins the phase-2 catalog registration of
// the "BIP Blueprint" component (design Rev 2, File Changes — Phase 2).
func TestMVPComponentsIncludesBIPPlan(t *testing.T) {
	components := MVPComponents()

	var found *Component
	for i := range components {
		if components[i].ID == model.ComponentBIPPlan {
			found = &components[i]
			break
		}
	}

	if found == nil {
		t.Fatalf("MVPComponents() missing %q component", model.ComponentBIPPlan)
	}
	if found.Name != "BIP Blueprint" {
		t.Errorf("BIP Blueprint component Name = %q, want %q", found.Name, "BIP Blueprint")
	}
	if found.Description == "" {
		t.Error("BIP Blueprint component Description is empty")
	}
}
