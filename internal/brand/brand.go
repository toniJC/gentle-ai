// Package brand centralizes the BIP Agent white-label identity: the typed
// CLI name, display name, tagline, data directory, and self-update gate.
// This is the single chokepoint that every rename/identity task in the
// Bipper brand layer routes through — see design v2 §1.
//
// Golden rule (never violate): this package MUST NOT touch the
// `<!-- gentle-ai:ID -->` marker namespace, the Go module import path, or
// the sddstatus SchemaName. See markerNamespace/importPathNamespace below
// and the guard tests in brand_test.go.
package brand

import (
	"fmt"
	"strings"
)

// CLIName is the command users type to invoke this fork of the CLI.
const CLIName = "bip-ai"

// DisplayName is the product name shown in banners, help text, and the TUI.
const DisplayName = "BIP Agent"

// PoweredBy is the attribution subtitle shown under the welcome-screen banner.
const PoweredBy = "Powered by BIP-Xtech Software Solutions Area"

// DocsURL is the documentation link shown in `bip-ai help`. It points at the
// BIP fork; a dedicated BIP documentation site can replace this value here
// (single chokepoint) once it exists.
const DocsURL = "https://github.com/toniJC/gentle-ai"

// DataDir is the directory name (under the user's home directory) where
// this fork stores state, backups, and caches: ~/.bip-ai.
const DataDir = ".bip-ai"

// SelfUpdateEnabled gates the upstream self-update mechanism. It is false
// for v1: BIP Agent ships via clone+build, not a release pipeline, so
// self-update must stay neutralized. See internal/update/registry.go
// (Group 2, PR2) for the consumer of this gate.
var SelfUpdateEnabled = false

// Tagline returns the product tagline for the given version string, e.g.
// Tagline("1.2.3") == "BIP Agent — disciplina antes que velocidad. v1.2.3".
func Tagline(version string) string {
	return fmt.Sprintf("%s — disciplina antes que velocidad. v%s", DisplayName, version)
}

// BIP Agent visual identity palette: banner gradient and TUI accent colors.
// Declared as plain hex strings (not lipgloss.Color) so this package stays
// free of UI-library dependencies; consumers (internal/tui/styles,
// internal/components/theme) wrap these in their own color types. These are
// ADDITIVE siblings to the existing Rose Pine palette (design v2 §1/§8),
// not overrides — see design v2 §8 for the "additive vs override" decision.
const (
	// ColorNavy is the BIP primary brand color.
	ColorNavy = "#0C2340"
	// ColorNavyBright is a lightened tint of the BIP navy used where the deep
	// primary navy would be illegible — notably the welcome-screen banner on
	// dark terminal backgrounds. It keeps the navy hue but stays readable.
	ColorNavyBright = "#2E6FB0"
	// ColorRed is the BIP accent brand color.
	ColorRed = "#DA291C"
	// ColorGreyLight and ColorGreyMedium are the supporting BIP greys.
	ColorGreyLight  = "#C8D0DA"
	ColorGreyMedium = "#9DA7B3"
)

// markerNamespace and importPathNamespace are the golden-rule-protected
// tokens that no Bipper brand-layer rename may ever touch: the
// `<!-- gentle-ai:ID -->` marker prefix and the upstream Go module import
// path. They live here so the guard tests in brand_test.go and any future
// rename tooling share a single source of truth.
const (
	markerNamespace     = "gentle-ai:"
	importPathNamespace = "github.com/gentleman-programming/gentle-ai"

	// importPathSuffix is the org/repo suffix shared by the full Go import
	// path AND the doc-URL form (e.g. "Gentleman-Programming/gentle-ai" in
	// GitHub links), which lacks the "github.com/" prefix. IsProtectedToken
	// matches on this shorter, more general suffix.
	importPathSuffix = "gentleman-programming/gentle-ai"
)

// IsProtectedToken reports whether s references a golden-rule-protected
// namespace (the gentle-ai: marker prefix or the upstream org/repo path,
// including its capitalized doc-URL form). The match is case-insensitive,
// per design v2 §5's Landmine-1 predicate.
func IsProtectedToken(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, strings.ToLower(markerNamespace)) ||
		strings.Contains(lower, importPathSuffix)
}
