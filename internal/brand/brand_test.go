package brand

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Golden-rule baseline (captured 2026-07-11, before any Bipper rename work
// landed on top of `main`). These are the measured counts of the two
// protected tokens across the full working tree. The design/spec assumed a
// marker baseline of 269; the actual measured count on this tree is 502
// (see apply-progress notes for the discrepancy).
//
// These are FLOOR values, not exact targets. The golden-rule violation we
// guard against is RENAMING the protected tokens (a find/replace of the
// marker namespace or the Go module path), which would DROP these counts as
// occurrences of the old token disappear. Adding new intra-module imports of
// internal/brand legitimately RAISES the import-path count (Go intra-module
// imports use the full module path), so an exact-equality guard would false-
// fail on every later PR that imports this package. We therefore assert the
// counts never fall BELOW baseline, and pin the go.mod module directive
// directly as the strongest, most direct anchor against a module rename.
const (
	baselineMarkerCount     = 502
	baselineImportPathCount = 756

	// goModModulePath is the exact module directive that a rename would
	// change first. Pinning it catches the golden-rule violation at its root,
	// independent of the tree-wide occurrence counts.
	goModModulePath = "module github.com/gentleman-programming/gentle-ai"
)

// repoRoot walks up from this test file's directory until it finds go.mod,
// giving a stable anchor regardless of `go test`'s working directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("repoRoot: unable to resolve caller for path resolution")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repoRoot: could not locate go.mod walking up from test file")
		}
		dir = parent
	}
}

// countOccurrences walks root and counts every occurrence of token across
// all readable files (binary/unreadable files are skipped, not failed).
// The internal/brand directory itself is excluded: this package legitimately
// references the protected tokens (as string literals, in doc comments, and
// in this guard test) to define and enforce the invariant — that is not a
// rename and must not perturb the baseline.
func countOccurrences(t *testing.T, root, token string) int {
	t.Helper()
	total := 0
	brandDir := filepath.Join(root, "internal", "brand")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			if path == brandDir {
				return filepath.SkipDir
			}
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			// Skip unreadable files (e.g. broken symlinks); not a test failure.
			return nil
		}
		total += strings.Count(string(data), token)
		return nil
	})
	if err != nil {
		t.Fatalf("countOccurrences(%q): walk failed: %v", token, err)
	}
	return total
}

func TestGoldenRuleMarkerCountAtOrAboveBaseline(t *testing.T) {
	root := repoRoot(t)
	got := countOccurrences(t, root, markerNamespace)
	if got < baselineMarkerCount {
		t.Fatalf("gentle-ai: marker count dropped below baseline: got %d, want >= %d (golden-rule violation: the marker namespace must never be renamed — a drop means occurrences were removed or renamed)", got, baselineMarkerCount)
	}
}

func TestGoldenRuleImportPathCountAtOrAboveBaseline(t *testing.T) {
	root := repoRoot(t)
	got := countOccurrences(t, root, importPathNamespace)
	if got < baselineImportPathCount {
		t.Fatalf("import path count dropped below baseline: got %d, want >= %d (golden-rule violation: the Go module import path must never be renamed — a drop means the module path was rewritten). Note: new intra-module imports of internal/brand legitimately raise this count.", got, baselineImportPathCount)
	}
}

// TestGoldenRuleGoModModuleUnchanged pins the go.mod module directive itself.
// This is the most direct anchor: a module rename changes this line first,
// and it is immune to the occurrence-count noise from added/removed imports.
func TestGoldenRuleGoModModuleUnchanged(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("reading go.mod: %v", err)
	}
	if !strings.Contains(string(data), goModModulePath) {
		t.Fatalf("go.mod module directive missing or changed: want a line %q (golden-rule violation: the Go module path must never be renamed)", goModModulePath)
	}
}

func TestCLINameIsNotMarkerNamespace(t *testing.T) {
	if CLIName == markerNamespace {
		t.Fatalf("CLIName must not collide with the protected marker namespace, got %q", CLIName)
	}
}

func TestIsProtectedTokenSkipsGoldenRuleNamespaces(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"exact marker prefix", "gentle-ai:", true},
		{"lowercase import path", "gentleman-programming/gentle-ai", true},
		{"mixed-case import path (doc URL casing)", "Gentleman-Programming/gentle-ai", true},
		{"marker prefix embedded in text", "<!-- gentle-ai:sdd-orchestrator -->", true},
		{"unrelated brand token", "bip-ai", false},
		{"unrelated tool name", "engram", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsProtectedToken(tt.input); got != tt.want {
				t.Errorf("IsProtectedToken(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestBrandConstants(t *testing.T) {
	if CLIName != "bip-ai" {
		t.Errorf("CLIName = %q, want %q", CLIName, "bip-ai")
	}
	if DisplayName != "BIP Agent" {
		t.Errorf("DisplayName = %q, want %q", DisplayName, "BIP Agent")
	}
	if DataDir != ".bip-ai" {
		t.Errorf("DataDir = %q, want %q", DataDir, ".bip-ai")
	}
	if SelfUpdateEnabled != false {
		t.Errorf("SelfUpdateEnabled = %v, want false", SelfUpdateEnabled)
	}
}

// TestPaletteConstants pins the BIP Agent visual identity palette (banner
// gradient, TUI accents) declared in brand.go. See design v2 §8 / spec R4.
func TestPaletteConstants(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"ColorNavy", ColorNavy, "#0C2340"},
		{"ColorRed", ColorRed, "#DA291C"},
		{"ColorGreyLight", ColorGreyLight, "#C8D0DA"},
		{"ColorGreyMedium", ColorGreyMedium, "#9DA7B3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestTagline(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{"1.2.3", "BIP Agent — disciplina antes que velocidad. v1.2.3"},
		{"0.0.1-dev", "BIP Agent — disciplina antes que velocidad. v0.0.1-dev"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			if got := Tagline(tt.version); got != tt.want {
				t.Errorf("Tagline(%q) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}
