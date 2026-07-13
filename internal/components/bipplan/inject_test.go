package bipplan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/agents"
	"github.com/gentleman-programming/gentle-ai/internal/agents/claude"
	"github.com/gentleman-programming/gentle-ai/internal/agents/opencode"
	"github.com/gentleman-programming/gentle-ai/internal/components/skills"
)

func claudeAdapter() agents.Adapter   { return claude.NewAdapter() }
func opencodeAdapter() agents.Adapter { return opencode.NewAdapter() }

// TestInjectWritesAllBIPPlanSkillsForClaude verifies the thin injector fans
// out all 14 opt-in bip-plan-* skills via the existing skills injection
// machinery (design Rev 2, Phase 2 File Changes — bipplan/inject.go).
func TestInjectWritesAllBIPPlanSkillsForClaude(t *testing.T) {
	home := t.TempDir()

	result, err := Inject(home, claudeAdapter())
	if err != nil {
		t.Fatalf("Inject() error = %v", err)
	}
	if !result.Changed {
		t.Fatal("Inject() first changed = false")
	}

	for _, id := range skills.BIPPlanSkillIDs() {
		path := filepath.Join(home, ".claude", "skills", string(id), "SKILL.md")
		info, statErr := os.Stat(path)
		if statErr != nil {
			t.Fatalf("expected bip-plan skill file %q: %v", path, statErr)
		}
		if info.Size() == 0 {
			t.Fatalf("bip-plan skill file %q is empty", path)
		}
	}
}

// TestInjectWritesAllBIPPlanSkillsForOpenCode triangulates the injector
// against a different adapter with a different skills directory layout.
func TestInjectWritesAllBIPPlanSkillsForOpenCode(t *testing.T) {
	home := t.TempDir()

	result, err := Inject(home, opencodeAdapter())
	if err != nil {
		t.Fatalf("Inject() error = %v", err)
	}
	if !result.Changed {
		t.Fatal("Inject() first changed = false")
	}

	path := filepath.Join(home, ".config", "opencode", "skills", "bip-plan-onboard", "SKILL.md")
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("expected bip-plan skill file %q: %v", path, statErr)
	}
}

// TestInjectIsIdempotent verifies a second run reports no changes.
func TestInjectIsIdempotent(t *testing.T) {
	home := t.TempDir()

	if _, err := Inject(home, claudeAdapter()); err != nil {
		t.Fatalf("Inject() first error = %v", err)
	}

	second, err := Inject(home, claudeAdapter())
	if err != nil {
		t.Fatalf("Inject() second error = %v", err)
	}
	if second.Changed {
		t.Fatal("Inject() second changed = true (not idempotent)")
	}
}
