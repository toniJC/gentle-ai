package assets

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestBIPPlanPersistence* covers design Rev 2 (obs 1792) / spec Rev 2 (obs
// 1791), hardened by Round-2 judgment-day (obs 1795): JD-B00 (handoff read
// keyed BY change-name, no foreign-slug scan, "(optional, when present)"
// preserved verbatim) and JD-B01 (per-skill MAP token assertion — NOT
// set-equality — so a token SWAP between two skills, e.g. ux-flows<->
// ux-journeys, is caught).
//
// STAGED ROLLOUT (chained PRs, per tasks obs 1796 slicing):
//   PR1 (this slice) — Task 0 (this file) + Task 1 (the shared doc). Only
//     the shared-doc-contract assertions are expected GREEN at PR1; every
//     per-skill migration assertion below is STATE-BASED: it inspects the
//     real embedded SKILL.md content and SKIPS (not fails) for any skill
//     dir that still uses the legacy `sdd/{change-name}/` namespace,
//     naming the skill and the PR that is expected to migrate it. Once a
//     skill file is edited by its owning PR, the extraction finds the new
//     `blueprint/{idea-slug}/<token>` form and the assertion for that skill
//     automatically starts asserting for real — no test-code edit needed to
//     "unskip" it, which removes the risk of a forgotten manual unskip.
//   PR2 — bip-plan-onboard, bip-plan-intake, sdd-propose/sdd-spec guard
//     bullets, orchestrator rule.
//   PR3 — 5 discovery skills (brief, prfaq, research-market,
//     research-domain, research-technical).
//   PR4 — 7 definition/breakdown skills (prd-create, prd-edit,
//     prd-validate, ux-flows, ux-journeys, ux-validate, epics-stories) +
//     final full-suite GREEN verification (Task 7).
// Full GREEN (every assertion in this file firing for real, zero skips)
// is only expected once PR4 lands.

// bipPlanExpectedTokens is the authoritative 14-row producer table from
// design Rev 2 (verified against the real 14 SKILL.md files). 13 distinct
// tokens: bip-plan-prd-create and bip-plan-prd-edit share the upsert key
// bip-plan-prd.
var bipPlanExpectedTokens = map[string]string{
	"bip-plan-onboard":            "bip-plan-onboard",
	"bip-plan-brief":              "bip-plan-brief",
	"bip-plan-prfaq":              "bip-plan-prfaq",
	"bip-plan-research-market":    "bip-plan-research-market",
	"bip-plan-research-domain":    "bip-plan-research-domain",
	"bip-plan-research-technical": "bip-plan-research-technical",
	"bip-plan-prd-create":         "bip-plan-prd",
	"bip-plan-prd-edit":           "bip-plan-prd",
	"bip-plan-prd-validate":       "bip-plan-prd-validate",
	"bip-plan-ux-flows":           "bip-plan-ux-flows",
	"bip-plan-ux-journeys":        "bip-plan-ux-journeys",
	"bip-plan-ux-validate":        "bip-plan-ux-validate",
	"bip-plan-epics-stories":      "bip-plan-epics-stories",
	"bip-plan-intake":             "bip-plan-intake",
}

// bipPlanMigratedInPR documents, per skill dir, the PR slice that is
// expected to land its namespace migration — purely informational, used in
// skip messages so a reader knows when to expect the real assertion.
var bipPlanMigratedInPR = map[string]string{
	"bip-plan-onboard":            "PR2",
	"bip-plan-intake":             "PR2",
	"bip-plan-brief":              "PR3",
	"bip-plan-prfaq":              "PR3",
	"bip-plan-research-market":    "PR3",
	"bip-plan-research-domain":    "PR3",
	"bip-plan-research-technical": "PR3",
	"bip-plan-prd-create":         "PR4",
	"bip-plan-prd-edit":           "PR4",
	"bip-plan-prd-validate":       "PR4",
	"bip-plan-ux-flows":           "PR4",
	"bip-plan-ux-journeys":        "PR4",
	"bip-plan-ux-validate":        "PR4",
	"bip-plan-epics-stories":      "PR4",
}

var bipPlanNewTokenPattern = regexp.MustCompile("`blueprint/\\{idea-slug\\}/(bip-plan-[a-z-]+)`")

func bipPlanSkillPath(dir string) string {
	return "skills/" + dir + "/SKILL.md"
}

// TestBIPPlanPersistenceTokenMap is the JD-B01-locked per-skill MAP
// assertion: extracted[skillDir] == expected[skillDir] for every one of the
// 14 skills, never a set-equality comparison. A token SWAP between two
// skills (e.g. ux-flows persisting under ux-journeys' token) fails this
// even though the SET of tokens produced would still look complete.
func TestBIPPlanPersistenceTokenMap(t *testing.T) {
	dirs := make([]string, 0, len(bipPlanExpectedTokens))
	for dir := range bipPlanExpectedTokens {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	for _, dir := range dirs {
		dir := dir
		expected := bipPlanExpectedTokens[dir]
		t.Run(dir, func(t *testing.T) {
			content := MustRead(bipPlanSkillPath(dir))

			match := bipPlanNewTokenPattern.FindStringSubmatch(content)
			if match == nil {
				t.Skipf("%s: not yet migrated to blueprint/{idea-slug}/<token> namespace — lands in %s (tasks obs 1796)", dir, bipPlanMigratedInPR[dir])
				return
			}

			extracted := match[1]
			if extracted != expected {
				t.Fatalf("%s: producer token MISMATCH — extracted %q, expected %q (per-skill MAP assertion, JD-B01)", dir, extracted, expected)
			}
		})
	}
}

// TestBIPPlanPersistenceLegacyNamespaceGone is the clean-cut guard: once a
// skill migrates, its file MUST NOT retain the legacy sdd/{change-name}/
// persistence key literal for its own token.
func TestBIPPlanPersistenceLegacyNamespaceGone(t *testing.T) {
	legacyPattern := regexp.MustCompile(`sdd/\{change-name\}/bip-plan-[a-z-]+`)

	dirs := make([]string, 0, len(bipPlanExpectedTokens))
	for dir := range bipPlanExpectedTokens {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	for _, dir := range dirs {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			content := MustRead(bipPlanSkillPath(dir))

			migrated := bipPlanNewTokenPattern.MatchString(content)
			if !migrated {
				t.Skipf("%s: not yet migrated — legacy namespace still expected until %s (tasks obs 1796)", dir, bipPlanMigratedInPR[dir])
				return
			}

			if legacyPattern.MatchString(content) {
				t.Fatalf("%s: migrated to the new namespace but STILL retains a legacy sdd/{change-name}/bip-plan-* key (clean-cut violation)", dir)
			}
		})
	}
}

// TestBIPPlanPersistenceSkillsReferenceSharedDoc asserts every migrated
// skill delegates mechanics to the new shared doc rather than re-inlining
// mem_save/mem_search boilerplate 14x.
func TestBIPPlanPersistenceSkillsReferenceSharedDoc(t *testing.T) {
	const sharedDocRef = "skills/_shared/bip-plan-phase-common.md"

	dirs := make([]string, 0, len(bipPlanExpectedTokens))
	for dir := range bipPlanExpectedTokens {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	for _, dir := range dirs {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			content := MustRead(bipPlanSkillPath(dir))

			migrated := bipPlanNewTokenPattern.MatchString(content)
			if !migrated {
				t.Skipf("%s: not yet migrated — shared-doc reference lands with its namespace migration in %s (tasks obs 1796)", dir, bipPlanMigratedInPR[dir])
				return
			}

			if !strings.Contains(content, sharedDocRef) {
				t.Fatalf("%s: migrated but does not reference %s", dir, sharedDocRef)
			}
		})
	}
}

// TestBIPPlanPersistenceConsumerCrossCheck is JD-B00-locked: sdd-propose
// and sdd-spec must read the bridge BY change-name key
// (blueprint/{change-name}/handoff), never scan for a foreign-slug handoff,
// and must preserve the "(optional, when present)" optionality marker
// verbatim. State-based: skips (does not fail) until Task 5 (PR2) lands the
// edit, since the current bullet still reads the legacy literal.
func TestBIPPlanPersistenceConsumerCrossCheck(t *testing.T) {
	consumers := []string{
		"skills/sdd-propose/SKILL.md",
		"skills/sdd-spec/SKILL.md",
	}

	const newReadKey = "blueprint/{change-name}/bip-plan-intake"
	const legacyReadKey = "sdd/{change-name}/bip-plan-intake"
	const optionalityMarker = "(optional, when present)"

	for _, path := range consumers {
		path := path
		t.Run(path, func(t *testing.T) {
			content := MustRead(path)

			if !strings.Contains(content, newReadKey) {
				t.Skipf("%s: not yet migrated to the bridge read key — lands in PR2 (Task 5, tasks obs 1796)", path)
				return
			}

			if strings.Contains(content, legacyReadKey) {
				t.Fatalf("%s: migrated to the new bridge key but the legacy %q read is still present (clean-cut violation)", path, legacyReadKey)
			}

			if !strings.Contains(content, optionalityMarker) {
				t.Fatalf("%s: missing the required %q optionality marker (JD-B00 LOCKED — must be preserved verbatim)", path, optionalityMarker)
			}

			if !strings.Contains(content, "blueprint/{change-name}/handoff") {
				t.Fatalf("%s: missing the change-name-keyed handoff read `blueprint/{change-name}/handoff` (JD-B00 LOCKED — must key by change-name, never scan for a foreign-slug handoff)", path)
			}
		})
	}
}

// TestBIPPlanPersistenceHandoffEnumeration asserts bip-plan-intake's
// handoff section enumerates each produced token (deduped, bip-plan-prd
// once). State-based: skips until Task 4 (PR2) writes the handoff section.
func TestBIPPlanPersistenceHandoffEnumeration(t *testing.T) {
	content := MustRead(bipPlanSkillPath("bip-plan-intake"))

	if !strings.Contains(content, "blueprint/{idea-slug}/handoff") {
		t.Skip("bip-plan-intake: handoff bridge section not yet written — lands in PR2 (Task 4, tasks obs 1796)")
	}

	expectedTokens := make(map[string]bool)
	for _, token := range bipPlanExpectedTokens {
		expectedTokens[token] = true
	}

	for token := range expectedTokens {
		key := "blueprint/{idea-slug}/" + token
		if !strings.Contains(content, key) {
			t.Fatalf("bip-plan-intake handoff: missing enumeration of produced token %q (%s) — producer/consumer agreement broken (D8, JD-005/007)", token, key)
		}
	}
}

// TestBIPPlanPersistenceSharedDocContract is the Task 1 GREEN target for
// THIS PR (PR1) — the only assertion set here that must pass without a
// skip once Task 1 lands, since it does not depend on any of the 14
// per-skill migrations.
func TestBIPPlanPersistenceSharedDocContract(t *testing.T) {
	const path = "skills/_shared/bip-plan-phase-common.md"
	content := MustRead(path)

	requiredSubstrings := []string{
		"## B.",
		"## C.",
		"## D.",
		"mem_search",
		"mem_get_observation",
		"mem_save",
		"capture_prompt: false",
		"skill_resolution",
		"Do NOT use previews as source",
	}
	for _, want := range requiredSubstrings {
		if !strings.Contains(content, want) {
			t.Errorf("%s: missing required content %q (Task 1 / design Rev 2 shared-doc Section B/C/D contract)", path, want)
		}
	}

	// D4 mint-fallback handshake keywords.
	mintFallbackKeywords := []string{
		"mint-fallback",
		"collision",
	}
	for _, want := range mintFallbackKeywords {
		if !strings.Contains(content, want) {
			t.Errorf("%s: missing D4 mint-fallback handshake keyword %q", path, want)
		}
	}

	// D5 active-index prompt-first guard keywords.
	activeIndexKeywords := []string{
		"active index",
		"STOP",
	}
	for _, want := range activeIndexKeywords {
		if !strings.Contains(content, want) {
			t.Errorf("%s: missing D5 active-index prompt-first guard keyword %q", path, want)
		}
	}
}

// TestBIPPlanPersistenceOrchestratorUnconsumedScoping is R3-001-locked
// (reliability review of PR2): the orchestrator's change-name adoption rule
// MUST scope to unconsumed hand-offs only, ASK on multiple candidates
// (mirroring bip-plan-phase-common.md Section B1 step 4), and MUST NOT
// trigger on the mere existence of "any handoff in the project" — the
// unguarded foreign-scan defect JD-B00 was meant to close at the minting
// step. This is a weak textual proxy for a behavioral rule; it cannot prove
// the orchestrator actually asks at runtime, only that the instruction text
// no longer contains the bare-existence trigger and does contain the
// unconsumed/ambiguity-ASK scoping.
func TestBIPPlanPersistenceOrchestratorUnconsumedScoping(t *testing.T) {
	const path = "claude/sdd-orchestrator-workflow.md"
	content := MustRead(path)

	if !strings.Contains(content, "unconsumed") {
		t.Errorf("%s: BIP Blueprint Hand-off rule must scope to \"unconsumed\" hand-offs (R3-001)", path)
	}
	if !strings.Contains(content, "consumed") {
		t.Errorf("%s: BIP Blueprint Hand-off rule must reference the `consumed` status (R3-001/R3-003)", path)
	}
	if !strings.Contains(content, "MUST ASK the user") {
		t.Errorf("%s: multiple-unconsumed-handoffs case must instruct the orchestrator to ASK the user, never auto-pick (R3-001)", path)
	}
	if !strings.Contains(content, "bip-plan-phase-common.md") {
		t.Errorf("%s: ambiguity handling must mirror bip-plan-phase-common.md Section B1 step 4 (R3-001)", path)
	}

	bareExistenceTrigger := regexp.MustCompile("blueprint/\\{idea-slug\\}/handoff` observation exists in the project")
	if bareExistenceTrigger.MatchString(content) {
		t.Errorf("%s: still contains the unguarded bare-existence trigger (\"...handoff` observation exists in the project\") — this is the exact JD-B00 defect (R3-001)", path)
	}
}

// TestBIPPlanPersistenceOnboardCollisionAllStatuses is R3-002-locked: the
// onboard collision-check MUST search all index statuses (active AND
// handed-off), not only status:active, and MUST NOT reactivate/upsert over
// a retired index.
func TestBIPPlanPersistenceOnboardCollisionAllStatuses(t *testing.T) {
	const path = "skills/bip-plan-onboard/SKILL.md"
	content := MustRead(path)

	if strings.Contains(content, "`blueprint/{derived-slug}/index` with `status: active`") {
		t.Errorf("%s: collision-check must not be scoped to `status: active` only — it must search ALL index statuses (R3-002)", path)
	}
	if !strings.Contains(content, "handed-off") {
		t.Errorf("%s: collision-check must explicitly mention checking `handed-off` indexes too (R3-002)", path)
	}
	if !strings.Contains(content, "Do NOT reactivate") {
		t.Errorf("%s: collision-check must state it does not reactivate/upsert over a retired index (R3-002)", path)
	}
}

// TestBIPPlanPersistenceOnboardCollisionClientNotice is R3-004-locked: when
// a collision suffix is applied, the skill must tell the client a
// same-named idea already exists and confirm whether to start a new idea or
// resume the existing one.
func TestBIPPlanPersistenceOnboardCollisionClientNotice(t *testing.T) {
	const path = "skills/bip-plan-onboard/SKILL.md"
	content := MustRead(path)

	if !strings.Contains(content, "already exists") {
		t.Errorf("%s: must tell the client a same-named idea already exists when a collision suffix is applied (R3-004)", path)
	}
	if !strings.Contains(content, "resume") {
		t.Errorf("%s: must confirm whether the client wants a new idea or to resume the existing one (R3-004)", path)
	}
}

// TestBIPPlanPersistenceHandoffConsumedTransition is R3-003-locked: the
// handoff bridge node must gain a `consumed` status transition, owned by
// sdd-propose (flips status after consuming), and documented in
// bip-plan-intake's status lifecycle note.
func TestBIPPlanPersistenceHandoffConsumedTransition(t *testing.T) {
	proposeContent := MustRead("skills/sdd-propose/SKILL.md")
	if !strings.Contains(proposeContent, "status") || !strings.Contains(proposeContent, "consumed") {
		t.Errorf("skills/sdd-propose/SKILL.md: must flip the consumed hand-off's status to `consumed` after reading it (R3-003)")
	}

	intakeContent := MustRead("skills/bip-plan-intake/SKILL.md")
	if !strings.Contains(intakeContent, "ready-for-sdd") || !strings.Contains(intakeContent, "consumed") {
		t.Errorf("skills/bip-plan-intake/SKILL.md: must document the status lifecycle ready-for-sdd -> consumed (R3-003)")
	}
}

// TestBIPPlanPersistenceSharedDocRegressionCompliance verifies the new
// shared doc does not trip the OTHER existing walkers, per design Rev 2
// D9 / JD-009B: it lives under skills/_shared/, contains "/bip-plan-" in
// its path (so bipplan_trademark_test.go DOES scan it) and must therefore
// be clean of bmad/bmm; it must not contain the stale review-lifecycle
// literal that language_contract_test.go scans for on every .md file.
func TestBIPPlanPersistenceSharedDocRegressionCompliance(t *testing.T) {
	const path = "skills/_shared/bip-plan-phase-common.md"
	content := MustRead(path)

	if !strings.Contains(path, "/bip-plan-") {
		t.Fatalf("sanity: expected path %q to contain \"/bip-plan-\" (trademark walker precondition)", path)
	}

	lower := strings.ToLower(content)
	for _, banned := range []string{"bmad", "bmm"} {
		if strings.Contains(lower, banned) {
			t.Errorf("%s: contains banned trademarked term %q", path, banned)
		}
	}

	if strings.Contains(content, "MUST review only fix-touched lines") {
		t.Errorf("%s: contains the stale review-lifecycle literal scanned by language_contract_test.go", path)
	}
}

// TestBIPPlanPersistenceDerivedFromCrossRef asserts sdd-propose and
// sdd-spec instruct that a drafted artifact consumed FROM a Blueprint
// handoff MUST carry a "Derived from: blueprint/{idea-slug}/*"
// cross-reference annotation (spec Rev 2, obs 1791, Requirement
// "Cross-reference integrity", Scenario "Cross-ref present").
func TestBIPPlanPersistenceDerivedFromCrossRef(t *testing.T) {
	consumers := []string{
		"skills/sdd-propose/SKILL.md",
		"skills/sdd-spec/SKILL.md",
	}

	const crossRefMarker = "Derived from: blueprint/{change-name}/*"

	for _, path := range consumers {
		path := path
		t.Run(path, func(t *testing.T) {
			content := MustRead(path)

			if !strings.Contains(content, crossRefMarker) {
				t.Fatalf("%s: missing the %q cross-reference instruction — SDD artifacts drafted from a consumed Blueprint handoff MUST carry this annotation (spec Rev 2 obs 1791, Cross-reference integrity)", path, crossRefMarker)
			}
		})
	}
}
