package uninstall

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/catalog"
	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// TestEveryMVPComponentIsUninstallable is the root-cause invariant that guards
// against judgment-day B-002: every component advertised by
// catalog.MVPComponents() MUST be handled by componentOperations, otherwise the
// uninstall flow (which enumerates catalog.MVPComponents() and default-selects
// them all) fails with `unsupported component ID`. Written FIRST (RED) to
// expose the blocker before the fix.
func TestEveryMVPComponentIsUninstallable(t *testing.T) {
	svc, err := NewService(t.TempDir(), t.TempDir(), "dev")
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	adapter, ok := svc.registry.Get(model.AgentClaudeCode)
	if !ok {
		t.Fatalf("claude-code adapter not registered")
	}

	for _, component := range catalog.MVPComponents() {
		id := component.ID
		if _, _, opErr := svc.componentOperations(adapter, id); opErr != nil {
			if strings.Contains(opErr.Error(), "unsupported component") {
				t.Errorf("componentOperations(%q) returned unsupported-component error: %v", id, opErr)
			} else {
				t.Errorf("componentOperations(%q) unexpected error: %v", id, opErr)
			}
		}
	}
}
