package tui

import (
	"slices"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
	"github.com/gentleman-programming/gentle-ai/internal/tui/screens"
)

// TestToggleFirstBIPPlanSkillFlipsOnboard proves the skill-picker cursor→row
// mapping is correct at the first BIP Blueprint row (judgment-day B-007):
// toggling the row at index len(SDD)+len(Foundation) must flip the FIRST
// bip-plan skill (bip-plan-onboard), NOT a foundation row. This guards the
// three-group cursor math that a prior ghost-row bug got wrong.
func TestToggleFirstBIPPlanSkillFlipsOnboard(t *testing.T) {
	all := screens.AllSkillsOrdered()

	// The default-selected set is exactly SDD + Foundation (bip-plan is opt-in),
	// so its length is the index of the first bip-plan row.
	firstBIPPlanIdx := len(screens.DefaultSelectedSkills())

	if firstBIPPlanIdx >= len(all) {
		t.Fatalf("firstBIPPlanIdx %d out of range for %d ordered skills", firstBIPPlanIdx, len(all))
	}
	if all[firstBIPPlanIdx] != model.SkillBIPPlanOnboard {
		t.Fatalf("row at index %d = %q, want first bip-plan skill %q (cursor math wrong / row is a foundation skill)",
			firstBIPPlanIdx, all[firstBIPPlanIdx], model.SkillBIPPlanOnboard)
	}

	m := &Model{}
	m.initSkillPicker()

	// bip-plan-onboard starts UNCHECKED (opt-in default).
	if slices.Contains(m.SkillPicker, model.SkillBIPPlanOnboard) {
		t.Fatalf("bip-plan-onboard should be unchecked by default (opt-in)")
	}

	m.Cursor = firstBIPPlanIdx
	m.toggleCurrentSkill()

	if !slices.Contains(m.SkillPicker, model.SkillBIPPlanOnboard) {
		t.Fatalf("toggling row %d did not select bip-plan-onboard; selection = %v", firstBIPPlanIdx, m.SkillPicker)
	}

	// Toggling again must flip it back off — confirming it targets exactly that
	// row, not a neighbouring foundation row.
	m.toggleCurrentSkill()
	if slices.Contains(m.SkillPicker, model.SkillBIPPlanOnboard) {
		t.Fatalf("re-toggling row %d did not deselect bip-plan-onboard; selection = %v", firstBIPPlanIdx, m.SkillPicker)
	}
}
