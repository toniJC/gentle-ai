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
// does NOT write the bip-plan skill files itself — proving the ownership guard
// (design Rev 2 D8 / judgment-day A-007) actually strips bip-plan IDs rather
// than being a no-op. It runs ONLY the ComponentSkills step into a fresh dir,
// so a present bip-plan file could only come from ComponentSkills (guard
// broken); an absent one proves the guard filtered it out.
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

	// The non-bip-plan skill from ComponentSkills MUST be present — proving the
	// step actually ran and wrote its own skills.
	creatorPath := filepath.Join(home, ".claude", "skills", "skill-creator", "SKILL.md")
	if _, statErr := os.Stat(creatorPath); statErr != nil {
		t.Fatalf("expected non-bip-plan skill file %q written by ComponentSkills: %v", creatorPath, statErr)
	}

	// The bip-plan skill MUST be ABSENT: because ONLY the ComponentSkills step
	// ran, its presence would prove the guard is a no-op. Its absence proves the
	// guard stripped the bip-plan ID before skills.Inject.
	onboardPath := filepath.Join(home, ".claude", "skills", "bip-plan-onboard", "SKILL.md")
	if _, statErr := os.Stat(onboardPath); statErr == nil {
		t.Fatalf("ownership guard is a no-op: ComponentSkills wrote bip-plan skill %q even though ComponentBIPPlan is selected as its owner", onboardPath)
	}
}

// TestFilterOutBIPPlanSkills is a direct unit test of the ownership-guard
// pure function (judgment-day A-003): it must remove ALL 14 bip-plan IDs,
// keep every non-bip-plan ID, preserve order, and be nil-safe.
func TestFilterOutBIPPlanSkills(t *testing.T) {
	bipPlan := skills.BIPPlanSkillIDs()
	if len(bipPlan) != 14 {
		t.Fatalf("BIPPlanSkillIDs() len = %d, want 14", len(bipPlan))
	}

	t.Run("nil input returns empty (nil-safe)", func(t *testing.T) {
		if got := filterOutBIPPlanSkills(nil); len(got) != 0 {
			t.Fatalf("filterOutBIPPlanSkills(nil) = %v, want empty", got)
		}
	})

	t.Run("removes all 14 bip-plan IDs, keeps others, preserves order", func(t *testing.T) {
		keep := []model.SkillID{model.SkillCreator, "some-other-skill", "another-skill"}

		// Interleave: keep[0], all bip-plan, keep[1], keep[2].
		input := []model.SkillID{keep[0]}
		input = append(input, bipPlan...)
		input = append(input, keep[1], keep[2])

		got := filterOutBIPPlanSkills(input)

		if len(got) != len(keep) {
			t.Fatalf("filterOutBIPPlanSkills len = %d (%v), want %d (%v)", len(got), got, len(keep), keep)
		}
		for i := range keep {
			if got[i] != keep[i] {
				t.Errorf("order not preserved: got[%d] = %q, want %q", i, got[i], keep[i])
			}
		}

		bipSet := make(map[model.SkillID]bool, len(bipPlan))
		for _, id := range bipPlan {
			bipSet[id] = true
		}
		for _, id := range got {
			if bipSet[id] {
				t.Errorf("bip-plan ID %q survived the filter", id)
			}
		}
	})

	t.Run("all bip-plan input returns empty", func(t *testing.T) {
		if got := filterOutBIPPlanSkills(append([]model.SkillID(nil), bipPlan...)); len(got) != 0 {
			t.Fatalf("filterOutBIPPlanSkills(allBipPlan) = %v, want empty", got)
		}
	})
}

// TestSyncBackupTargetsIncludesBIPPlanSkills verifies that when ComponentBIPPlan
// is in the sync selection, syncBackupTargets returns the 14 bip-plan skill
// paths for an opted-in adapter. Without this the pre-sync backup snapshot would
// not cover re-injected bip-plan skills, so a user-edited bip-plan skill could be
// overwritten by sync with no rollback (judgment-day NEW-001).
func TestSyncBackupTargetsIncludesBIPPlanSkills(t *testing.T) {
	home := t.TempDir()
	adapters := resolveAdapters([]model.AgentID{model.AgentClaudeCode})
	selection := model.Selection{
		Agents:     []model.AgentID{model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentBIPPlan},
	}

	// bip-plan is opt-in: backup targets are only declared for adapters that
	// already have the skills installed. Simulate an opted-in install by
	// materializing the 14 skill dirs so bipPlanInstalledForAdapter() is true.
	for _, id := range skills.BIPPlanSkillIDs() {
		dir := filepath.Join(home, ".claude", "skills", string(id))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %q: %v", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
			t.Fatalf("write skill: %v", err)
		}
	}

	targets := syncBackupTargets(home, "", selection, adapters)

	set := make(map[string]bool, len(targets))
	for _, p := range targets {
		set[p] = true
	}

	for _, id := range skills.BIPPlanSkillIDs() {
		want := filepath.Join(home, ".claude", "skills", string(id), "SKILL.md")
		if !set[want] {
			t.Fatalf("syncBackupTargets missing bip-plan skill path %q\ntargets=%v", want, targets)
		}
	}
}
