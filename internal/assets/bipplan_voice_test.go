package assets

import (
	"io/fs"
	"strings"
	"testing"
)

// TestBIPPlanSkillsUseGuidedVoice is an automatable proxy (design Rev 2 D9)
// for the "guided, self-service, non-PM" voice requirement over whatever
// skills/bip-plan-* skills currently exist. It does not assert completeness
// (that is a later wiring slice's concern) — only that present skills:
//
//  1. Contain a guided-questions / elicitation section header, so the skill
//     visibly walks the client through questions rather than assuming they
//     already know what to provide.
//  2. Do not use unexplained BMAD/PM jargon terms from the banned list
//     without pairing them with a plain-language inline definition nearby.
func TestBIPPlanSkillsUseGuidedVoice(t *testing.T) {
	elicitationHeaders := []string{
		"## Guided Questions",
		"## Elicitation",
		"## Questions to Ask",
	}

	var checked int
	if err := fs.WalkDir(FS, "skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasPrefix(path, "skills/bip-plan-") || !strings.HasSuffix(path, "/SKILL.md") {
			return nil
		}

		checked++
		content := MustRead(path)

		hasHeader := false
		for _, header := range elicitationHeaders {
			if strings.Contains(content, header) {
				hasHeader = true
				break
			}
		}
		if !hasHeader {
			t.Errorf("%s: missing a guided-questions/elicitation section header (one of %v)", path, elicitationHeaders)
		}

		for _, term := range bannedJargonTerms {
			checkBannedJargon(t, path, content, term)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk embedded skills: %v", err)
	}

	if checked == 0 {
		t.Skip("no bip-plan-* SKILL.md files embedded yet")
	}
}

// bannedJargonTerms lists PM/BMAD-style jargon that MUST NOT appear in a
// bip-plan-* skill unless immediately paired with a plain-language
// definition (design Rev 2 D9, spec "Guided self-service language").
var bannedJargonTerms = []string{
	"TAM",
	"OKR",
	"SAM",
	"SOM",
	"MoSCoW",
	"RICE score",
}

// checkBannedJargon fails t if term appears in content without an inline
// plain-language definition nearby on the same line (heuristic: the term's
// line must also contain a parenthetical or an explanatory cue like "i.e."
// or "means" or "—" right after it).
func checkBannedJargon(t *testing.T, path, content, term string) {
	t.Helper()

	for _, line := range strings.Split(content, "\n") {
		if !strings.Contains(line, term) {
			continue
		}
		if strings.Contains(line, "(") && strings.Contains(line, ")") {
			continue // parenthetical inline definition present
		}
		if strings.Contains(line, "i.e.") || strings.Contains(line, "means") || strings.Contains(line, "meaning") {
			continue
		}
		t.Errorf("%s: uses banned jargon %q without an inline plain-language definition on the same line: %q", path, term, strings.TrimSpace(line))
	}
}
