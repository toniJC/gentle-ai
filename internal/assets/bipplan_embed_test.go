package assets

import (
	"testing"
)

// bipPlanAuthoritativeSkillIDs is the single source of truth for the 14
// bip-plan-* skill directories defined by design Rev 2 D2:
//   - Phase 1 — Discovery (6)
//   - Phase 2 — Definition (6)
//   - Phase 3 — Breakdown (1)
//   - Bridge (1)
var bipPlanAuthoritativeSkillIDs = []string{
	// Phase 1 — Discovery
	"bip-plan-onboard",
	"bip-plan-brief",
	"bip-plan-prfaq",
	"bip-plan-research-market",
	"bip-plan-research-domain",
	"bip-plan-research-technical",
	// Phase 2 — Definition
	"bip-plan-prd-create",
	"bip-plan-prd-edit",
	"bip-plan-prd-validate",
	"bip-plan-ux-flows",
	"bip-plan-ux-journeys",
	"bip-plan-ux-validate",
	// Phase 3 — Breakdown
	"bip-plan-epics-stories",
	// Bridge
	"bip-plan-intake",
}

// TestBIPPlanSkillsAreCompletelyEmbedded is the deferred embed-completeness
// gate (design Rev 2 T1.2 / T2.5). It asserts ALL 14 authoritative bip-plan-*
// skill directories are embedded and each has a non-empty SKILL.md. This test
// is intentionally RED until every skill in bipPlanAuthoritativeSkillIDs has
// been authored under internal/assets/skills/.
func TestBIPPlanSkillsAreCompletelyEmbedded(t *testing.T) {
	if got := len(bipPlanAuthoritativeSkillIDs); got != 14 {
		t.Fatalf("bipPlanAuthoritativeSkillIDs has %d entries, want 14 (design Rev 2 D2 authoritative list)", got)
	}

	for _, id := range bipPlanAuthoritativeSkillIDs {
		t.Run(id, func(t *testing.T) {
			path := "skills/" + id + "/SKILL.md"
			content, err := Read(path)
			if err != nil {
				t.Fatalf("Read(%q) error = %v — skill not embedded", path, err)
			}
			if len(content) < 50 {
				t.Fatalf("Read(%q) content suspiciously short (%d bytes)", path, len(content))
			}
		})
	}
}
