package screens

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/tui/styles"
)

func TestSkillPickerCanonicalRowsAndActions(t *testing.T) {
	skills := AllSkillsOrdered()
	labels := []string{
		"SDD Init", "SDD Explore", "SDD Propose", "SDD Spec", "SDD Design", "SDD Tasks", "SDD Apply", "SDD Verify", "SDD Archive", "SDD Onboard", "Judgment Day",
		"Go Testing", "Skill Creator", "Skill Improver", "Branch & PR", "Issue Creation", "Skill Registry", "Chained PR", "Cognitive Doc Design", "Comment Writer", "Work Unit Commits",
		"BIP Plan: Onboard", "BIP Plan: Brief", "BIP Plan: PR/FAQ", "BIP Plan: Market Research", "BIP Plan: Domain Research", "BIP Plan: Technical Research", "BIP Plan: PRD Create", "BIP Plan: PRD Edit", "BIP Plan: PRD Validate", "BIP Plan: UX Flows", "BIP Plan: UX Journeys", "BIP Plan: UX Validate", "BIP Plan: Epics & Stories", "BIP Plan: Intake",
	}
	if len(skills) != len(labels) {
		t.Fatalf("canonical skills = %d, want %d", len(skills), len(labels))
	}
	for i, skill := range skills {
		if got := skillLabelFor(skill); got != labels[i] || !strings.Contains(RenderSkillPicker(skills, i, 0), styles.Cursor+"[x] "+labels[i]) {
			t.Errorf("canonical row %d for %q has label %q or focus mismatch", i, skill, got)
		}
	}
	for i, action := range SkillPickerOptions() {
		if !strings.Contains(RenderSkillPicker(skills, len(skills)+i, 0), styles.Cursor+action) {
			t.Errorf("cursor %d does not focus action %q", len(skills)+i, action)
		}
	}
	total := len(skills) + len(SkillPickerOptions())
	wantFooter := fmt.Sprintf("Rows %d-%d of %d", total, total, total)
	if view := RenderSkillPicker(skills, len(skills)+1, 7); !strings.Contains(view, styles.Cursor+"Back") || strings.Contains(view, "SDD Init") || !strings.Contains(view, wantFooter) {
		t.Fatal("small viewport did not follow Back with a scroll hint")
	}
}
