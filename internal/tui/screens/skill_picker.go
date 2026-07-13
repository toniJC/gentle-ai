package screens

import (
	"strings"

	"github.com/gentleman-programming/gentle-ai/internal/model"
	"github.com/gentleman-programming/gentle-ai/internal/tui/styles"
)

// sddSkillIDs are the SDD orchestrator skills shown in the first group.
var sddSkillIDs = []model.SkillID{
	model.SkillSDDInit,
	model.SkillSDDExplore,
	model.SkillSDDPropose,
	model.SkillSDDSpec,
	model.SkillSDDDesign,
	model.SkillSDDTasks,
	model.SkillSDDApply,
	model.SkillSDDVerify,
	model.SkillSDDArchive,
	model.SkillSDDOnboard,
	model.SkillJudgmentDay,
}

// foundationSkillIDs are the baseline/learning skills shown in the second group.
var foundationSkillIDs = []model.SkillID{
	model.SkillGoTesting,
	model.SkillCreator,
	model.SkillImprover,
	model.SkillBranchPR,
	model.SkillIssueCreation,
	model.SkillSkillRegistry,
	model.SkillChainedPR,
	model.SkillCognitiveDoc,
	model.SkillCommentWriter,
	model.SkillWorkUnitCommits,
}

// bipPlanSkillIDs are the 14 opt-in BIP Blueprint planning-layer skills shown
// in the third group (design Rev 2 D2/D3). They are deliberately absent from
// AllSkillIDs()/PresetFullGentleman (see internal/components/skills/presets.go);
// this is their only reachable client-facing install path in the TUI.
var bipPlanSkillIDs = []model.SkillID{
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

// skillLabels maps each SkillID to a human-readable display label.
var skillLabels = map[model.SkillID]string{
	model.SkillSDDInit:                  "SDD Init",
	model.SkillSDDExplore:               "SDD Explore",
	model.SkillSDDPropose:               "SDD Propose",
	model.SkillSDDSpec:                  "SDD Spec",
	model.SkillSDDDesign:                "SDD Design",
	model.SkillSDDTasks:                 "SDD Tasks",
	model.SkillSDDApply:                 "SDD Apply",
	model.SkillSDDVerify:                "SDD Verify",
	model.SkillSDDArchive:               "SDD Archive",
	model.SkillSDDOnboard:               "SDD Onboard",
	model.SkillJudgmentDay:              "Judgment Day",
	model.SkillGoTesting:                "Go Testing",
	model.SkillCreator:                  "Skill Creator",
	model.SkillImprover:                 "Skill Improver",
	model.SkillBranchPR:                 "Branch & PR",
	model.SkillIssueCreation:            "Issue Creation",
	model.SkillSkillRegistry:            "Skill Registry",
	model.SkillChainedPR:                "Chained PR",
	model.SkillCognitiveDoc:             "Cognitive Doc Design",
	model.SkillCommentWriter:            "Comment Writer",
	model.SkillWorkUnitCommits:          "Work Unit Commits",
	model.SkillBIPPlanOnboard:           "BIP Plan: Onboard",
	model.SkillBIPPlanBrief:             "BIP Plan: Brief",
	model.SkillBIPPlanPRFAQ:             "BIP Plan: PR/FAQ",
	model.SkillBIPPlanResearchMarket:    "BIP Plan: Market Research",
	model.SkillBIPPlanResearchDomain:    "BIP Plan: Domain Research",
	model.SkillBIPPlanResearchTechnical: "BIP Plan: Technical Research",
	model.SkillBIPPlanPRDCreate:         "BIP Plan: PRD Create",
	model.SkillBIPPlanPRDEdit:           "BIP Plan: PRD Edit",
	model.SkillBIPPlanPRDValidate:       "BIP Plan: PRD Validate",
	model.SkillBIPPlanUXFlows:           "BIP Plan: UX Flows",
	model.SkillBIPPlanUXJourneys:        "BIP Plan: UX Journeys",
	model.SkillBIPPlanUXValidate:        "BIP Plan: UX Validate",
	model.SkillBIPPlanEpicsStories:      "BIP Plan: Epics & Stories",
	model.SkillBIPPlanIntake:            "BIP Plan: Intake",
}

// SkillPickerOptions returns the action buttons shown after the skill checkboxes.
func SkillPickerOptions() []string {
	return []string{"Continue", "Back"}
}

// AllSkillsOrdered returns all skills in display order: SDD group first, then
// Foundation, then the opt-in BIP Blueprint group. Derived from the SAME
// three local groups rendered by RenderSkillPicker so navigable-row indices
// (tui/model.go cursor math) always map to a real, visible checkbox
// (judgment-day risk: pre-existing count coupling — see design Rev 2 D3).
func AllSkillsOrdered() []model.SkillID {
	all := make([]model.SkillID, 0, len(sddSkillIDs)+len(foundationSkillIDs)+len(bipPlanSkillIDs))
	all = append(all, sddSkillIDs...)
	all = append(all, foundationSkillIDs...)
	all = append(all, bipPlanSkillIDs...)
	return all
}

// DefaultSelectedSkills returns the skills pre-checked when the custom skill
// picker opens: SDD + Foundation groups, but NOT the BIP Blueprint group. The
// bip-plan group is opt-in (matching the "BIP Blueprint (opt-in)" heading and
// the component picker, which renders bip-plan unchecked) — it stays navigable
// and selectable, just not pre-selected (judgment-day B-005).
func DefaultSelectedSkills() []model.SkillID {
	selected := make([]model.SkillID, 0, len(sddSkillIDs)+len(foundationSkillIDs))
	selected = append(selected, sddSkillIDs...)
	selected = append(selected, foundationSkillIDs...)
	return selected
}

// SkillPickerOptionCount returns the total number of navigable rows on the skill picker screen.
func SkillPickerOptionCount() int {
	return len(AllSkillsOrdered()) + len(SkillPickerOptions())
}

// RenderSkillPicker renders the skill selection screen for custom preset mode.
func RenderSkillPicker(selectedSkills []model.SkillID, cursor int) string {
	var b strings.Builder

	b.WriteString(styles.TitleStyle.Render("Select Skills"))
	b.WriteString("\n\n")
	b.WriteString(styles.SubtextStyle.Render("Toggle skills with enter or space. SDD and Foundation skills are pre-selected; BIP Blueprint is opt-in."))
	b.WriteString("\n\n")

	selectedSet := make(map[model.SkillID]struct{}, len(selectedSkills))
	for _, s := range selectedSkills {
		selectedSet[s] = struct{}{}
	}

	allSkills := AllSkillsOrdered()

	// ── SDD Skills group ──────────────────────────────────────────────────────
	b.WriteString(styles.HeadingStyle.Render("SDD Skills"))
	b.WriteString("\n")

	for idx, skillID := range sddSkillIDs {
		_, checked := selectedSet[skillID]
		focused := idx == cursor
		label := skillLabelFor(skillID)
		b.WriteString(renderCheckbox(label, checked, focused))
	}

	b.WriteString("\n")

	// ── Foundation Skills group ───────────────────────────────────────────────
	b.WriteString(styles.HeadingStyle.Render("Foundation Skills"))
	b.WriteString("\n")

	for i, skillID := range foundationSkillIDs {
		idx := len(sddSkillIDs) + i
		_, checked := selectedSet[skillID]
		focused := idx == cursor
		label := skillLabelFor(skillID)
		b.WriteString(renderCheckbox(label, checked, focused))
	}

	b.WriteString("\n")

	// ── BIP Blueprint (opt-in) group ─────────────────────────────────────────
	b.WriteString(styles.HeadingStyle.Render("BIP Blueprint (opt-in)"))
	b.WriteString("\n")

	for i, skillID := range bipPlanSkillIDs {
		idx := len(sddSkillIDs) + len(foundationSkillIDs) + i
		_, checked := selectedSet[skillID]
		focused := idx == cursor
		label := skillLabelFor(skillID)
		b.WriteString(renderCheckbox(label, checked, focused))
	}

	b.WriteString("\n")

	// ── Action buttons ────────────────────────────────────────────────────────
	actionOffset := cursor - len(allSkills)
	b.WriteString(renderOptions(SkillPickerOptions(), actionOffset))
	b.WriteString("\n")
	b.WriteString(styles.HelpStyle.Render("j/k: navigate • space/enter: toggle • esc: back"))

	return b.String()
}

// skillLabelFor returns the human-readable label for a skill ID.
func skillLabelFor(id model.SkillID) string {
	if label, ok := skillLabels[id]; ok {
		return label
	}
	return string(id)
}
