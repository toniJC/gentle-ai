package catalog

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// bipPlanAuthoritativeSkillIDs mirrors design Rev 2 D2's authoritative 14-ID
// list. Fixes judgment-day B-003: CLI `--skills bip-plan-*` must be accepted
// by normalizeSkills (internal/cli/validate.go), which allowlists from
// catalog.MVPSkills().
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

// TestMVPSkillsIncludeAllBipPlanSkills ensures every bip-plan-* skill ID is
// registered in mvpSkills so `--skills bip-plan-*` is accepted, even though
// bip-plan is deliberately NOT part of AllSkillIDs()/any preset (D3 opt-in).
func TestMVPSkillsIncludeAllBipPlanSkills(t *testing.T) {
	catalogSet := make(map[model.SkillID]bool)
	for _, s := range MVPSkills() {
		catalogSet[s.ID] = true
	}

	for _, id := range bipPlanAuthoritativeSkillIDs {
		if !catalogSet[id] {
			t.Errorf("bip-plan skill %q missing from catalog mvpSkills — CLI --skills would reject it", id)
		}
	}
}
