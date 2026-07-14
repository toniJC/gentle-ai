package model

import "testing"

// TestBIPPlanSkillIDConstants pins the 14 additive SkillBIPPlan* constants
// (design Rev 2 D2/D6). These live in a dedicated trailing const block with a
// sentinel comment to localize rebase collisions (A-005/B-009), NOT appended
// to the existing SkillID block.
func TestBIPPlanSkillIDConstants(t *testing.T) {
	cases := []struct {
		name string
		got  SkillID
		want string
	}{
		{"SkillBIPPlanOnboard", SkillBIPPlanOnboard, "bip-plan-onboard"},
		{"SkillBIPPlanBrief", SkillBIPPlanBrief, "bip-plan-brief"},
		{"SkillBIPPlanPRFAQ", SkillBIPPlanPRFAQ, "bip-plan-prfaq"},
		{"SkillBIPPlanResearchMarket", SkillBIPPlanResearchMarket, "bip-plan-research-market"},
		{"SkillBIPPlanResearchDomain", SkillBIPPlanResearchDomain, "bip-plan-research-domain"},
		{"SkillBIPPlanResearchTechnical", SkillBIPPlanResearchTechnical, "bip-plan-research-technical"},
		{"SkillBIPPlanPRDCreate", SkillBIPPlanPRDCreate, "bip-plan-prd-create"},
		{"SkillBIPPlanPRDEdit", SkillBIPPlanPRDEdit, "bip-plan-prd-edit"},
		{"SkillBIPPlanPRDValidate", SkillBIPPlanPRDValidate, "bip-plan-prd-validate"},
		{"SkillBIPPlanUXFlows", SkillBIPPlanUXFlows, "bip-plan-ux-flows"},
		{"SkillBIPPlanUXJourneys", SkillBIPPlanUXJourneys, "bip-plan-ux-journeys"},
		{"SkillBIPPlanUXValidate", SkillBIPPlanUXValidate, "bip-plan-ux-validate"},
		{"SkillBIPPlanEpicsStories", SkillBIPPlanEpicsStories, "bip-plan-epics-stories"},
		{"SkillBIPPlanIntake", SkillBIPPlanIntake, "bip-plan-intake"},
	}

	if len(cases) != 14 {
		t.Fatalf("expected 14 SkillBIPPlan* constants, got %d", len(cases))
	}

	seen := make(map[string]bool, len(cases))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.got) != tc.want {
				t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
			}
			if seen[tc.want] {
				t.Errorf("duplicate SkillID string %q", tc.want)
			}
			seen[tc.want] = true
		})
	}
}
