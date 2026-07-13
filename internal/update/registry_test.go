package update

import (
	"context"
	"os"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/brand"
	"github.com/gentleman-programming/gentle-ai/internal/system"
)

// TestMain forces brand.SelfUpdateEnabled=true for the internal/update test
// suite, restoring the historical 5-tool registry (with gentle-ai at
// Tools[0]) that the pre-existing tests in check_test.go assert against
// positionally/by count. This isolates the neutralization behavior into the
// dedicated TestBuildTools_SelfUpdateDisabled test below, which overrides the
// flag locally, rather than rewriting every positional assertion in
// check_test.go. See spec R8.
func TestMain(m *testing.M) {
	if err := os.Unsetenv("GENTLE_AI_CHANNEL"); err != nil {
		panic(err)
	}

	original := brand.SelfUpdateEnabled
	brand.SelfUpdateEnabled = true
	Tools = buildTools()

	code := m.Run()

	brand.SelfUpdateEnabled = original
	Tools = buildTools()

	os.Exit(code)
}

// TestBuildTools_SelfUpdateDisabled asserts that when brand.SelfUpdateEnabled
// is false, the gentle-ai self-update entry is excluded from the built tool
// registry, leaving only the third-party tools (engram, gga, and the two
// OpenCode plugins).
func TestBuildTools_SelfUpdateDisabled(t *testing.T) {
	original := brand.SelfUpdateEnabled
	brand.SelfUpdateEnabled = false
	defer func() { brand.SelfUpdateEnabled = original }()

	tools := buildTools()

	if len(tools) != 4 {
		t.Fatalf("len(buildTools()) = %d, want 4", len(tools))
	}
	for _, tool := range tools {
		if tool.Name == "gentle-ai" {
			t.Fatalf("buildTools() included gentle-ai self-update entry while SelfUpdateEnabled=false")
		}
	}
}

// TestCheckFiltered_GentleAIExcludedWhenSelfUpdateDisabled is the T2.4/R3
// defense-in-depth verification: with the gentle-ai self-update entry gated
// out of the registry, CheckFiltered(["gentle-ai"]) — the exact call
// internal/app's selfUpdate() makes before the TUI/CLI dispatch — MUST return
// an empty result set, not merely a "check-failed" entry. This is what lets
// callers like internal/app.selfUpdate treat "no result" as "nothing to do"
// and degrade gracefully without a network call or binary replace.
func TestCheckFiltered_GentleAIExcludedWhenSelfUpdateDisabled(t *testing.T) {
	origEnabled := brand.SelfUpdateEnabled
	origTools := Tools
	brand.SelfUpdateEnabled = false
	Tools = buildTools()
	defer func() {
		brand.SelfUpdateEnabled = origEnabled
		Tools = origTools
	}()

	results := CheckFiltered(context.Background(), "1.0.0", system.PlatformProfile{}, []string{"gentle-ai"})

	if len(results) != 0 {
		t.Fatalf("CheckFiltered([\"gentle-ai\"]) = %d results, want 0 (got %+v)", len(results), results)
	}
}
