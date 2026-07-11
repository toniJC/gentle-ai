package brand

import "testing"

// TestBIPPackIsInertAndConsistent asserts the Path B scaffold (BrandPack
// contract type + BIP value) exists and mirrors the live chokepoint
// constants. This is a structural/data test: BIP has no runtime effect and
// nothing in the codebase reads it yet (see design v2 §1) — there is no
// loader or branching logic to triangulate against, so a single assertion
// per field is sufficient (structural task, one possible output).
func TestBIPPackIsInertAndConsistent(t *testing.T) {
	var pack BrandPack = BIP

	if pack.CLIName != CLIName {
		t.Errorf("BIP.CLIName = %q, want %q (must mirror the chokepoint constant)", pack.CLIName, CLIName)
	}
	if pack.DisplayName != DisplayName {
		t.Errorf("BIP.DisplayName = %q, want %q (must mirror the chokepoint constant)", pack.DisplayName, DisplayName)
	}
	if pack.DataDir != DataDir {
		t.Errorf("BIP.DataDir = %q, want %q (must mirror the chokepoint constant)", pack.DataDir, DataDir)
	}
}
