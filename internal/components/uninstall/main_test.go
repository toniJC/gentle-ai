package uninstall

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain isolates XDG_CONFIG_HOME (and related real-filesystem lookup
// vars) for every test in this package.
//
// Why: CompleteUninstall() fans out across ALL registered agent adapters,
// including VSCodeCopilot. On non-darwin platforms, the vscode adapter's
// vscodeUserDir() reads os.Getenv("XDG_CONFIG_HOME") BEFORE falling back to
// the caller-supplied homeDir (internal/agents/vscode/adapter.go). Without
// this isolation, any test in this package that calls CompleteUninstall()
// (or any other all-adapter fan-out) on a Linux CI runner silently reads
// the runner's REAL ~/.config/Code/User/mcp.json instead of the test's
// isolated t.TempDir(), which can fail with a JSON parse error depending on
// what (if anything) is present on the runner
// (TestCompleteUninstallManualActionMentionsBrandCLIName was the observed
// failure). This never reproduces on macOS because the adapter's darwin
// branch does not consult XDG_CONFIG_HOME at all — only Linux CI exposed
// it, so this fix cannot be proven RED on a darwin development machine; the
// isolation below is applied package-wide (not just to the one leaking
// test) so any future test added to this package that exercises
// CompleteUninstall() or similar fan-out is protected by construction.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "uninstall-pkg-xdg-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	restore := os.Getenv("XDG_CONFIG_HOME")
	hadRestore := true
	if _, ok := os.LookupEnv("XDG_CONFIG_HOME"); !ok {
		hadRestore = false
	}
	if err := os.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg")); err != nil {
		panic(err)
	}

	code := m.Run()

	if hadRestore {
		_ = os.Setenv("XDG_CONFIG_HOME", restore)
	} else {
		_ = os.Unsetenv("XDG_CONFIG_HOME")
	}

	os.Exit(code)
}
