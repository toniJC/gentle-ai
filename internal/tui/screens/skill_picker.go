package screens

import (
	"fmt"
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
func RenderSkillPicker(selectedSkills []model.SkillID, cursor, height int) string {
	var b strings.Builder

	b.WriteString(styles.TitleStyle.Render("Select Skills"))
	b.WriteString("\n\n")
	b.WriteString(styles.SubtextStyle.Render("Toggle skills with enter or space. SDD and Foundation skills are pre-selected; BIP Blueprint is opt-in."))
	b.WriteString("\n\n")

	selectedSet := make(map[model.SkillID]struct{}, len(selectedSkills))
	for _, s := range selectedSkills {
		selectedSet[s] = struct{}{}
	}

	allSkills, actions := AllSkillsOrdered(), SkillPickerOptions()
	total := len(allSkills) + len(actions)
	foundationStart := len(sddSkillIDs)
	bipStart := len(sddSkillIDs) + len(foundationSkillIDs)
	start, end := skillPickerWindow(cursor, height, total)
	for idx := start; idx < end; idx++ {
		if idx < len(allSkills) {
			if idx == start || idx == foundationStart || idx == bipStart {
				var heading string
				switch {
				case idx < foundationStart:
					heading = "SDD Skills"
				case idx < bipStart:
					heading = "Foundation Skills"
				default:
					heading = "BIP Blueprint (opt-in)"
				}
				if idx == foundationStart || idx == bipStart {
					b.WriteString("\n")
				}
				b.WriteString(styles.HeadingStyle.Render(heading) + "\n")
			}
			_, checked := selectedSet[allSkills[idx]]
			b.WriteString(renderCheckbox(skillLabelFor(allSkills[idx]), checked, idx == cursor))
		} else {
			focus := -1
			if idx == len(allSkills) {
				b.WriteString("\n")
			}
			if idx == cursor {
				focus = 0
			}
			b.WriteString(renderOptions([]string{actions[idx-len(allSkills)]}, focus))
		}
	}
	if start > 0 || end < total {
		b.WriteString(styles.SubtextStyle.Render(fmt.Sprintf("Rows %d-%d of %d", start+1, end, total)) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(styles.HelpStyle.Render("j/k: navigate • space/enter: toggle • esc: back"))

	return b.String()
}

func skillPickerWindow(cursor, height, total int) (int, int) {
	if height <= 0 || total <= height-8 {
		return 0, total
	}
	visible := max(1, height-8)
	start := max(0, min(cursor-visible/2, total-visible))
	return start, start + visible
}

// skillLabelFor returns the human-readable label for a skill ID.
func skillLabelFor(id model.SkillID) string {
	if label, ok := skillLabels[id]; ok {
		return label
	}
	return string(id)
}
