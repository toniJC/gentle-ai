package assets

import (
	"io/fs"
	"strings"
	"testing"
)

// TestBIPPlanSkillsAreTrademarkSafe walks every embedded skills/bip-plan-*
// directory (whatever currently exists — this test is designed to pass
// incrementally as bip-plan-* skills are authored across delivery slices,
// per design Rev 2 D2/D9) and asserts zero case-insensitive occurrences of
// "bmad" or "bmm" in filenames or file contents.
//
// This is NOT a completeness check (it does not assert all 14 authoritative
// IDs exist yet — that belongs to a later wiring slice's embed test). It is
// a pure trademark-safety guard over whatever bip-plan-* skills are present.
func TestBIPPlanSkillsAreTrademarkSafe(t *testing.T) {
	banned := []string{"bmad", "bmm"}

	var checked int
	if err := fs.WalkDir(FS, "skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.Contains(path, "/bip-plan-") && !strings.HasPrefix(path, "skills/bip-plan-") {
			return nil
		}

		checked++
		lowerPath := strings.ToLower(path)
		for _, term := range banned {
			if strings.Contains(lowerPath, term) {
				t.Errorf("%s: filename contains banned trademarked term %q", path, term)
			}
		}

		content := MustRead(path)
		lowerContent := strings.ToLower(content)
		for _, term := range banned {
			if strings.Contains(lowerContent, term) {
				t.Errorf("%s: file content contains banned trademarked term %q (case-insensitive)", path, term)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk embedded skills: %v", err)
	}

	if checked == 0 {
		t.Skip("no bip-plan-* skill files embedded yet")
	}
}
