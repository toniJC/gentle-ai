package screens

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// bipPlanAuthoritativeSkillIDsForTest mirrors design Rev 2 D2's authoritative
// 14-ID list (also pinned in internal/assets/bipplan_embed_test.go and
// internal/model/bipplan_skills_test.go).
var bipPlanAuthoritativeSkillIDsForTest = []model.SkillID{
	model.SkillBIPPlanOnboard,
	model.SkillBIPPlanBrief,
	model.SkillBIPPlanPRFAQ,
	model.SkillBIPPlanResearchMarket,
	model.SkillBIPPlanResearchDomain,
	model.SkillBIPPlanResearchTechnical,
	model.SkillBIPPlanPRDCreate,
	model.SkillBIPPlanPRDEdit,
	model.SkillBIPPlanPRDValidate,
	model.SkillBIPPlanUXFlows,
	model.SkillBIPPlanUXJourneys,
	model.SkillBIPPlanUXValidate,
	model.SkillBIPPlanEpicsStories,
	model.SkillBIPPlanIntake,
}

// TestBipPlanSkillIDsGroupContainsAllFourteen fixes judgment-day B-004: the 14
// bip-plan-* skills must be selectable from the TUI skill picker via a
// dedicated opt-in group.
func TestBipPlanSkillIDsGroupContainsAllFourteen(t *testing.T) {
	if len(bipPlanSkillIDs) != 14 {
		t.Fatalf("bipPlanSkillIDs has %d entries, want 14", len(bipPlanSkillIDs))
	}

	set := make(map[model.SkillID]struct{}, len(bipPlanSkillIDs))
	for _, id := range bipPlanSkillIDs {
		set[id] = struct{}{}
	}

	for _, want := range bipPlanAuthoritativeSkillIDsForTest {
		if _, ok := set[want]; !ok {
			t.Errorf("bipPlanSkillIDs missing %q", want)
		}
	}
}

// TestSkillLabelsCoverBipPlanGroup ensures every bip-plan skill has a
// human-readable label so skillLabelFor never falls back to the raw ID.
func TestSkillLabelsCoverBipPlanGroup(t *testing.T) {
	for _, id := range bipPlanSkillIDs {
		if _, ok := skillLabels[id]; !ok {
			t.Errorf("skillLabels missing entry for %q", id)
		}
	}
}

// TestAllSkillsOrderedIncludesBipPlanGroup ensures the navigable-row count
// (cursor math in tui/model.go) accounts for the new opt-in group.
func TestAllSkillsOrderedIncludesBipPlanGroup(t *testing.T) {
	all := AllSkillsOrdered()
	want := len(sddSkillIDs) + len(foundationSkillIDs) + len(bipPlanSkillIDs)
	if len(all) != want {
		t.Fatalf("AllSkillsOrdered() len = %d, want %d (sdd=%d + foundation=%d + bipPlan=%d)",
			len(all), want, len(sddSkillIDs), len(foundationSkillIDs), len(bipPlanSkillIDs))
	}

	set := make(map[model.SkillID]struct{}, len(all))
	for _, id := range all {
		set[id] = struct{}{}
	}
	for _, id := range bipPlanSkillIDs {
		if _, ok := set[id]; !ok {
			t.Errorf("AllSkillsOrdered() missing bip-plan skill %q", id)
		}
	}
}

// TestSkillPickerOptionCountMatchesLocalGroups is the design-mandated fix for
// the pre-existing count coupling: SkillPickerOptionCount must derive from
// the SAME local groups rendered by RenderSkillPicker, so every navigable row
// maps to a real, visible checkbox.
func TestSkillPickerOptionCountMatchesLocalGroups(t *testing.T) {
	want := len(sddSkillIDs) + len(foundationSkillIDs) + len(bipPlanSkillIDs) + len(SkillPickerOptions())
	if got := SkillPickerOptionCount(); got != want {
		t.Fatalf("SkillPickerOptionCount() = %d, want %d", got, want)
	}
}

// TestRenderSkillPickerShowsBipPlanGroup ensures the third group heading and
// at least one bip-plan label are rendered.
func TestRenderSkillPickerShowsBipPlanGroup(t *testing.T) {
	out := RenderSkillPicker(nil, 0, 0)
	if !strings.Contains(out, "BIP Blueprint") {
		t.Fatalf("RenderSkillPicker output missing BIP Blueprint group heading:\n%s", out)
	}
	if !strings.Contains(out, skillLabelFor(model.SkillBIPPlanOnboard)) {
		t.Fatalf("RenderSkillPicker output missing bip-plan skill label:\n%s", out)
	}
}
