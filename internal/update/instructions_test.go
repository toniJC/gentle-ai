package update

import (
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/brand"
	"github.com/gentleman-programming/gentle-ai/internal/system"
)

// TestUpdateHint_OpenCodePluginToolsMentionBrandCLIName verifies the shared
// opencode-plugin hint (updateHint's default branch for
// opencode-subagent-statusline / opencode-sdd-engram-manage) routes its typed
// upgrade command through brand.CLIName.
func TestUpdateHint_OpenCodePluginToolsMentionBrandCLIName(t *testing.T) {
	for _, name := range []string{"opencode-subagent-statusline", "opencode-sdd-engram-manage"} {
		t.Run(name, func(t *testing.T) {
			got := updateHint(ToolInfo{Name: name}, system.PlatformProfile{})
			want := brand.CLIName + " upgrade"
			if !strings.Contains(got, want) {
				t.Errorf("updateHint(%q) = %q, should contain %q", name, got, want)
			}
		})
	}
}

// TestOpenCodeRegisteredNotMaterializedHint_MentionsBrandCLIName verifies the
// pending-materialization hint routes its typed upgrade command through
// brand.CLIName.
func TestOpenCodeRegisteredNotMaterializedHint_MentionsBrandCLIName(t *testing.T) {
	got := openCodeRegisteredNotMaterializedHint(ToolInfo{Name: "sdd-engram-plugin", NpmPackage: "opencode-sdd-engram-manage"})
	want := "Run " + brand.CLIName + " upgrade"
	if !strings.Contains(got, want) {
		t.Errorf("openCodeRegisteredNotMaterializedHint() = %q, should contain %q", got, want)
	}
}
