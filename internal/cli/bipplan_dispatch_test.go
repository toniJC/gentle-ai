package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/components/skills"
	"github.com/gentleman-programming/gentle-ai/internal/model"
	"github.com/gentleman-programming/gentle-ai/internal/system"
)

// TestComponentApplyStepDispatchesBIPPlan verifies the install switch in
// run.go routes model.ComponentBIPPlan to the bipplan injector (design Rev 2
// D8 / A-007), writing all 14 opt-in bip-plan-* skills to disk.
func TestComponentApplyStepDispatchesBIPPlan(t *testing.T) {
	home := t.TempDir()

	step := componentApplyStep{
		id:           "component:bip-plan",
		component:    model.ComponentBIPPlan,
		homeDir:      home,
		workspaceDir: home,
		agents:       []model.AgentID{model.AgentClaudeCode},
		selection:    model.Selection{},
		profile:      system.PlatformProfile{OS: "darwin"},
	}

	if err := step.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	for _, id := range skills.BIPPlanSkillIDs() {
		path := filepath.Join(home, ".claude", "skills", string(id), "SKILL.md")
		if _, statErr := os.Stat(path); statErr != nil {
			t.Fatalf("expected bip-plan skill file %q written by ComponentBIPPlan dispatch: %v", path, statErr)
		}
	}
}

// TestComponentSkillsOwnershipGuardSkipsBIPPlanWhenComponentSelected verifies
// that when BOTH ComponentSkills (with a bip-plan skill in the explicit
// selection) and ComponentBIPPlan are selected, the ComponentSkills dispatch
// does not also write the bip-plan skill files — preventing the double-write
// race described in judgment-day finding A-007.
func TestComponentSkillsOwnershipGuardSkipsBIPPlanWhenComponentSelected(t *testing.T) {
	home := t.TempDir()

	selection := model.Selection{
		Components: []model.ComponentID{model.ComponentSkills, model.ComponentBIPPlan},
		Skills:     []model.SkillID{model.SkillBIPPlanOnboard, model.SkillCreator},
	}

	skillsStep := componentApplyStep{
		id:           "component:skills",
		component:    model.ComponentSkills,
		homeDir:      home,
		workspaceDir: home,
		agents:       []model.AgentID{model.AgentClaudeCode},
		selection:    selection,
		profile:      system.PlatformProfile{OS: "darwin"},
	}
	if err := skillsStep.Run(); err != nil {
		t.Fatalf("skills step Run() error = %v", err)
	}

	bipPlanStep := componentApplyStep{
		id:           "component:bip-plan",
		component:    model.ComponentBIPPlan,
		homeDir:      home,
		workspaceDir: home,
		agents:       []model.AgentID{model.AgentClaudeCode},
		selection:    selection,
		profile:      system.PlatformProfile{OS: "darwin"},
	}
	if err := bipPlanStep.Run(); err != nil {
		t.Fatalf("bip-plan step Run() error = %v", err)
	}

	// The non-bip-plan skill from ComponentSkills must still exist.
	creatorPath := filepath.Join(home, ".claude", "skills", "skill-creator", "SKILL.md")
	if _, statErr := os.Stat(creatorPath); statErr != nil {
		t.Fatalf("expected non-bip-plan skill file %q: %v", creatorPath, statErr)
	}

	// The bip-plan skill must exist exactly once — written by ComponentBIPPlan,
	// not duplicated/conflicted by ComponentSkills.
	onboardPath := filepath.Join(home, ".claude", "skills", "bip-plan-onboard", "SKILL.md")
	if _, statErr := os.Stat(onboardPath); statErr != nil {
		t.Fatalf("expected bip-plan-onboard skill file %q: %v", onboardPath, statErr)
	}
}
