# BIP Plan — Common Persistence Protocol

Boilerplate identical across all `bip-plan-*` client-facing planning skills. Every `bip-plan-*` skill MUST load this alongside its own `SKILL.md` and follow Section B (retrieval), Section C (persistence), and Section D (return envelope) below rather than re-inlining `mem_search`/`mem_save` mechanics per skill.

This document is NOT a `SKILL.md` — it carries no YAML frontmatter and is never invoked directly. It is a fork-owned, additive file (design Rev 2 D2 / MAINTENANCE.md isolation rule): it does not edit or replace `skills/_shared/sdd-phase-common.md`, which remains the SDD-engineering-phase equivalent.

## A. Namespace

Every `bip-plan-*` artifact lives under one stable topic-key stem: `blueprint/{idea-slug}/{token}`. The `idea-slug` is a frozen kebab-case identifier minted once (normally by `bip-plan-onboard`) and carried by every downstream skill for the rest of the planning journey. `{token}` is the skill's own artifact token (its own `bip-plan-*` name, unchanged from skill to skill except where a skill explicitly shares an upsert key with another — e.g. `bip-plan-prd-create` and `bip-plan-prd-edit` both target `bip-plan-prd`).

## B. Artifact Retrieval (Engram Mode)

**CRITICAL**: `mem_search` returns short PREVIEWS, not full content. You MUST call `mem_get_observation(id)` for EVERY artifact you need. **Do NOT use previews as source material** — skipping the full-content read produces wrong output.

**Run all searches in parallel** — do NOT search sequentially:

```
mem_search(query: "blueprint/{idea-slug}/{token}", project: "{project}") → save ID
```

Then **run all retrievals in parallel**:

```
mem_get_observation(id: {saved_id}) → full content (REQUIRED)
```

### B1. Slug-discovery handshake (design Rev 2 D4 — skip-onboard mint-fallback)

Every `bip-plan-*` skill, not only `bip-plan-onboard`, MUST be able to resolve the current `idea-slug` before it can retrieve or persist anything. Follow this 4-step handshake, in order, and stop at the first step that resolves:

1. **Prompt/context carries the slug.** If the launch prompt or conversation context already names an `idea-slug` AND that slug resolves to an ACTIVE `index` observation (`blueprint/{idea-slug}/index`, `status: active`) — use it. Do not re-derive or re-ask.
2. **Single active index.** Else, `mem_search("blueprint/", project)` for `index` observations. If exactly ONE has `status: active`, adopt its `idea-slug`.
3. **Mint-fallback (derive-from-title).** Else, if NO index resolves but the context carries an idea/brief title (the client just described what they want to build, with no prior `bip-plan-onboard` run) — DERIVE a kebab-case slug from that title, run the same collision-check `bip-plan-onboard` would run (append `-2`, `-3`, ... on collision), CREATE a fresh `index` observation with `status: active`, and proceed. This is the mint-fallback: it exists so a client who skips `bip-plan-onboard` and starts mid-chain does not deadlock waiting for a step they never ran.
4. **Ambiguous — ASK.** Else (multiple active indexes, or no derivable title) — STOP and ASK the client which idea-slug to use, or whether to start a new one. Never guess between multiple active graphs.

### B2. Active-index prompt-first guard (design Rev 2 D5)

Before ANY `mem_save` in Section C, the resolved `idea-slug` MUST correspond to an `index` observation with `status: active`. If no active index resolves via B1 — STOP and ASK rather than writing into a possibly-wrong or already-retired idea graph. This guard runs every time, even for skills that are not `bip-plan-onboard`.

## C. Artifact Persistence

Every `bip-plan-*` phase that produces an artifact MUST persist it. Skipping this breaks the downstream chain — later phases and the eventual `bip-plan-intake` handoff will not find your output.

```
mem_save(
  title: "blueprint/{idea-slug}/{token}",
  topic_key: "blueprint/{idea-slug}/{token}",
  type: "architecture",
  project: "{project}",
  capture_prompt: false,
  content: "{your full artifact markdown}"
)
```

`topic_key` enables upserts — saving again to the SAME `{idea-slug}/{token}` pair updates the existing observation rather than duplicating it. This is how `bip-plan-prd-edit` updates the artifact `bip-plan-prd-create` wrote, and how `bip-plan-prd-validate` may upsert `bip-plan-prd` after fixing a validation gap.

`capture_prompt: false` is mandatory for `bip-plan-*` artifacts because they are automated pipeline outputs, not human/proactive memory saves. Set it when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing the save.

### openspec/hybrid mode

Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode's filesystem convention.

### none mode

Return the artifact in conversation only. Do not write any files or call `mem_save`.

## D. Return Envelope

> **CRITICAL — Response ordering**: Your FINAL output MUST be text (the return envelope), NOT a tool call. If you need to save to Engram (`mem_save`), do it BEFORE your final text response.

Every `bip-plan-*` phase MUST return a structured envelope:

- `status`: `success`, `partial`, or `blocked`
- `executive_summary`: 1-3 sentence summary of what was done
- `artifacts`: list of artifact keys/paths written
- `next_recommended`: the next `bip-plan-*` phase to run, or "none"
- `risks`: risks discovered, or "None"
- `skill_resolution`: how skills were loaded — `paths-injected` (received exact skill paths from the orchestrator), `fallback-registry` (self-loaded paths from a skill registry), `fallback-path` (loaded via an explicit `SKILL: Load` path), or `none` (no skills loaded)

Example:

```markdown
**Status**: success
**Summary**: Brief captured for `acme-loyalty-app`. Problem, audience, and urgency confirmed with the client.
**Artifacts**: Engram `blueprint/acme-loyalty-app/bip-plan-brief`
**Next**: bip-plan-prfaq
**Risks**: None
**Skill Resolution**: paths-injected
```
