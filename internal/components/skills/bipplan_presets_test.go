package skills

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// bipPlanAuthoritativeSkillIDs mirrors design Rev 2 D2's authoritative 14-ID
// list.
var bipPlanAuthoritativeSkillIDs = []model.SkillID{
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

// TestBIPPlanSkillIDsExist ensures BIPPlanSkillIDs() exposes all 14
// authoritative bip-plan-* skill IDs (design Rev 2 D3/D6).
func TestBIPPlanSkillIDsExist(t *testing.T) {
	got := BIPPlanSkillIDs()
	if len(got) != 14 {
		t.Fatalf("BIPPlanSkillIDs() len = %d, want 14", len(got))
	}

	set := make(map[model.SkillID]struct{}, len(got))
	for _, id := range got {
		set[id] = struct{}{}
	}
	for _, want := range bipPlanAuthoritativeSkillIDs {
		if _, ok := set[want]; !ok {
			t.Errorf("BIPPlanSkillIDs() missing %q", want)
		}
	}
}

// TestBIPPlanSkillsAreOptInNotInAllSkillIDs is the D3/D4 opt-in-mechanism
// guarantee: bip-plan-* must stay OUT of AllSkillIDs() (and therefore out of
// PresetFullGentleman) so TestSkillsForPresetFullIncludesAll and
// components/golden_test.go TestGoldenConfigs remain green (A-003/B-010).
func TestBIPPlanSkillsAreOptInNotInAllSkillIDs(t *testing.T) {
	all := AllSkillIDs()
	allSet := make(map[model.SkillID]struct{}, len(all))
	for _, id := range all {
		allSet[id] = struct{}{}
	}

	for _, id := range bipPlanAuthoritativeSkillIDs {
		if _, ok := allSet[id]; ok {
			t.Errorf("bip-plan skill %q must NOT be in AllSkillIDs() (opt-in only, D3/D4)", id)
		}
	}
}

// TestBIPPlanSkillsAreOptInNotInFullPreset mirrors the guarantee above
// directly against PresetFullGentleman output.
func TestBIPPlanSkillsAreOptInNotInFullPreset(t *testing.T) {
	full := SkillsForPreset(model.PresetFullGentleman)
	fullSet := make(map[model.SkillID]struct{}, len(full))
	for _, id := range full {
		fullSet[id] = struct{}{}
	}

	for _, id := range bipPlanAuthoritativeSkillIDs {
		if _, ok := fullSet[id]; ok {
			t.Errorf("bip-plan skill %q must NOT be in PresetFullGentleman (opt-in only, D3/D4)", id)
		}
	}
}
