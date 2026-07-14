package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/brand"
)

func TestHelpContainsAllCommands(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.0.0-test")
	output := buf.String()

	commands := []string{"install", "uninstall", "sync", "sdd-status", "sdd-continue", "review start", "review finalize", "review validate", "review status", "review-start", "review-resume", "review-bundle-export", "review-bundle-import", "review-validate", "update", "upgrade", "restore", "version"}
	for _, cmd := range commands {
		if !strings.Contains(output, cmd) {
			t.Errorf("help output missing command %q", cmd)
		}
	}
}

func TestHelpPresentsFlatReviewCommandsAsCompatibilityPaths(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.0.0-test")
	output := buf.String()
	if !strings.Contains(output, "COMPATIBILITY COMMANDS\n  review-start") || !strings.Contains(output, "Normal review path; ordinary authority is compact state plus receipt") {
		t.Fatalf("help does not separate facade from compatibility commands:\n%s", output)
	}
}

func TestHelpContainsVersion(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.2.3")
	if !strings.Contains(buf.String(), "v1.2.3") {
		t.Error("help output should contain the version string")
	}
}

func TestHelpDescribesCurrentReviewAuthorityAndCompatibilitySyntax(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.0.0-test")
	output := buf.String()
	for _, want := range []string{
		"ordinary authority is compact state plus receipt",
		"Read-only legacy v1 surface; rejects new v1 authority",
		"Read-only legacy v1 surface; rejects mutation",
		"Read shipped v1 authority without mutation",
		"Export compact current-state transport or a legacy v1 chain transport",
		"receipt/request extras apply only to legacy v1 transport",
		"--receipt <path> (--request <path> | --lineage <id> --gate <gate>)",
		"native mode needs lineage/gate and derives authority",
		"optional compatibility or exceptional inputs",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("help output missing %q", want)
		}
	}
}

func TestHelpRejectsStaleMutableAndMandatoryReviewWording(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.0.0-test")
	output := buf.String()
	for _, stale := range []string{
		"build a target and append to the review store",
		"Append a lifecycle step",
		"Export the validated full chain as a portable content-addressed bundle",
		"--bundle <path> --policy <path> --ledger <path> --evidence <path>",
		"Canonical empty ledger bytes",
	} {
		if strings.Contains(output, stale) {
			t.Fatalf("help output retains stale review contract %q:\n%s", stale, output)
		}
	}
}

func TestHelpCommandsHeadingIsAligned(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.2.3")
	if !strings.Contains(buf.String(), "\nCOMMANDS\n  install") {
		t.Fatalf("help output has inconsistent command indentation:\n%s", buf.String())
	}
}

// TestHelpUsesBrandCLIName verifies the help heredoc routes its typed-command
// tokens (header, USAGE lines, closing "Run '<cli> help'") through
// brand.CLIName/brand.DisplayName, and routes the doc URL through brand.DocsURL.
func TestHelpUsesBrandCLIName(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.2.3")
	output := buf.String()

	if !strings.Contains(output, brand.DisplayName) {
		t.Errorf("help header should contain brand.DisplayName %q", brand.DisplayName)
	}
	if !strings.Contains(output, "USAGE\n  "+brand.CLIName+"                     Launch interactive TUI") {
		t.Errorf("help USAGE line 1 should route through brand.CLIName %q:\n%s", brand.CLIName, output)
	}
	if !strings.Contains(output, brand.CLIName+" <command> [flags]") {
		t.Errorf("help USAGE line 2 should route through brand.CLIName %q:\n%s", brand.CLIName, output)
	}
	if !strings.Contains(output, "Run '"+brand.CLIName+" help' for this message.") {
		t.Errorf("help closing line should route through brand.CLIName %q:\n%s", brand.CLIName, output)
	}
	if !strings.Contains(output, "Documentation: "+brand.DocsURL) {
		t.Errorf("doc URL should route through brand.DocsURL %q:\n%s", brand.DocsURL, output)
	}
	if strings.Contains(output, "Gentleman-Programming/gentle-ai") {
		t.Errorf("help output must not leak the upstream doc URL:\n%s", output)
	}
}
