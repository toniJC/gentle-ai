package model

// --- BIP Blueprint planning layer (additive; do not merge into upstream test files) ---
// Fork-owned test file: validates that ComponentBIPPlan is part of the default
// full-gentleman install set, kept isolated to localize rebase collisions.

import (
	"slices"
	"testing"
)

func TestComponentsForPresetFullGentlemanIncludesBIPPlanByDefault(t *testing.T) {
	got := ComponentsForPreset(PresetFullGentleman, PersonaGentleman)

	if !slices.Contains(got, ComponentBIPPlan) {
		t.Fatalf("ComponentsForPreset(PresetFullGentleman, ...) missing ComponentBIPPlan by default: %v", got)
	}
}

func TestComponentsForPresetMinimalDoesNotIncludeBIPPlan(t *testing.T) {
	got := ComponentsForPreset(PresetMinimal, PersonaGentleman)

	if slices.Contains(got, ComponentBIPPlan) {
		t.Fatalf("ComponentsForPreset(PresetMinimal, ...) unexpectedly includes ComponentBIPPlan: %v", got)
	}
}

func TestComponentsForPresetEcosystemOnlyDoesNotIncludeBIPPlan(t *testing.T) {
	got := ComponentsForPreset(PresetEcosystemOnly, PersonaGentleman)

	if slices.Contains(got, ComponentBIPPlan) {
		t.Fatalf("ComponentsForPreset(PresetEcosystemOnly, ...) unexpectedly includes ComponentBIPPlan: %v", got)
	}
}

func TestWithBIPPlanDefaultAppendsWhenAbsent(t *testing.T) {
	in := []ComponentID{ComponentEngram, ComponentSDD}

	got := WithBIPPlanDefault(in)

	if !slices.Contains(got, ComponentBIPPlan) {
		t.Fatalf("WithBIPPlanDefault() did not append ComponentBIPPlan: %v", got)
	}
	count := 0
	for _, c := range got {
		if c == ComponentBIPPlan {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("WithBIPPlanDefault() appended ComponentBIPPlan %d times, want 1: %v", count, got)
	}
}

func TestWithBIPPlanDefaultDoesNotDuplicateWhenPresent(t *testing.T) {
	in := []ComponentID{ComponentEngram, ComponentBIPPlan, ComponentSDD}

	got := WithBIPPlanDefault(in)

	count := 0
	for _, c := range got {
		if c == ComponentBIPPlan {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("WithBIPPlanDefault() duplicated ComponentBIPPlan, got %d occurrences: %v", count, got)
	}
	if len(got) != len(in) {
		t.Fatalf("WithBIPPlanDefault() changed slice length when already present: got %v, want same as %v", got, in)
	}
}
