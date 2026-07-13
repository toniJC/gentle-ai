package assets

import (
	"io/fs"
	"regexp"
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

// checkBannedJargon fails t if term appears as a WHOLE WORD in content without
// an inline plain-language definition that follows the term on the same line.
//
// Word-boundary matching (\bTERM\b) avoids false positives where the term is a
// substring of an ordinary word — e.g. "SOM" in "SOMe", "SAM" in "SAMple". The
// definition heuristic is tightened: the explanatory cue (a parenthetical, a
// dash/colon gloss, or "i.e."/"means"/"meaning") must appear AFTER the term on
// the line, not merely anywhere on the line, so an unrelated parenthetical
// elsewhere in the sentence no longer counts as a definition.
func checkBannedJargon(t *testing.T, path, content, term string) {
	t.Helper()

	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(term) + `\b`)

	for _, line := range strings.Split(content, "\n") {
		loc := pattern.FindStringIndex(line)
		if loc == nil {
			continue
		}

		after := line[loc[1]:]
		if hasInlineDefinition(after) {
			continue
		}

		t.Errorf("%s: uses banned jargon %q without an inline plain-language definition after it on the same line: %q", path, term, strings.TrimSpace(line))
	}
}

// hasInlineDefinition reports whether the text following a jargon term on the
// same line carries a plain-language gloss: a parenthetical "(...)", an "i.e."
// clause, a "means"/"meaning" clause, or a dash/colon gloss.
func hasInlineDefinition(after string) bool {
	if strings.Contains(after, "(") && strings.Contains(after, ")") {
		return true
	}
	if strings.Contains(after, "i.e.") || strings.Contains(after, "means") || strings.Contains(after, "meaning") {
		return true
	}
	trimmed := strings.TrimLeft(after, " ")
	if strings.HasPrefix(trimmed, "—") || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, ":") {
		return true
	}
	return false
}
