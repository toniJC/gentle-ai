package planner

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/catalog"
	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// TestEveryMVPComponentIsResolvable is the root-cause invariant that guards
// against judgment-day B-001/A-001: every component advertised by
// catalog.MVPComponents() MUST be present in planner.MVPGraph(), otherwise
// resolver.Resolve rejects it with "unknown component" and selecting the
// component aborts the entire install (making its run.go dispatch case dead
// code). Written FIRST (RED) to expose the blocker before the fix.
func TestEveryMVPComponentIsResolvable(t *testing.T) {
	graph := MVPGraph()
	resolver := NewResolver(graph)

	for _, component := range catalog.MVPComponents() {
		id := component.ID

		if !graph.Has(id) {
			t.Errorf("catalog component %q is missing from planner.MVPGraph(); resolver.Resolve would reject it", id)
		}

		if _, err := resolver.Resolve(model.Selection{
			Agents:     []model.AgentID{model.AgentClaudeCode},
			Components: []model.ComponentID{id},
		}); err != nil {
			t.Errorf("resolver.Resolve({%q}) error = %v; every catalog component must resolve for a single-component selection", id, err)
		}
	}
}
