// Package bipplan is a thin injector for the "BIP Blueprint" component
// (design Rev 2, Phase 2). It installs the 14 opt-in bip-plan-* planning
// skills via the existing generic skills injection machinery. Unlike the
// internal/components/sdd package, it does not manage system prompts,
// slash commands, sub-agents, or MCP overlays — it is a fan-out of a fixed
// skill set, nothing more.
package bipplan

import (
	"github.com/gentleman-programming/gentle-ai/internal/agents"
	"github.com/gentleman-programming/gentle-ai/internal/components/skills"
)

// InjectionResult mirrors skills.InjectionResult so callers do not need to
// import the skills package just to read the outcome of Inject.
type InjectionResult struct {
	Changed bool
	Files   []string
	Skipped []string
}

// Inject writes the embedded SKILL.md files for every opt-in BIP Blueprint
// planning-layer skill (skills.BIPPlanSkillIDs()) to the correct directory
// for the given agent adapter, reusing skills.Inject rather than
// reimplementing embedding or file-write logic.
func Inject(homeDir string, adapter agents.Adapter) (InjectionResult, error) {
	result, err := skills.Inject(homeDir, adapter, skills.BIPPlanSkillIDs())
	if err != nil {
		return InjectionResult{}, err
	}

	skipped := make([]string, 0, len(result.Skipped))
	for _, id := range result.Skipped {
		skipped = append(skipped, string(id))
	}

	return InjectionResult{Changed: result.Changed, Files: result.Files, Skipped: skipped}, nil
}
