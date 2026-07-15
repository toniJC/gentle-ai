# BIP Plan Status Contract

Shared read-only status contract for `/bip-plan-status`. Use this before reporting on a Blueprint idea so the report does not guess state or drift from the index. This is a lean, human-readable status view over a single Blueprint idea graph — it is NOT the SDD engineering status schema (`skills/_shared/sdd-status-contract.md`); Blueprint has no openspec/hybrid store, no native binary, and no dependency/task/review state machine, so this contract does not attempt to mirror that shape.

## Purpose

`/bip-plan-status` answers "where am I in the BIP Blueprint journey?" for a client. It is strictly read-only: it never writes, patches, or mutates `blueprint/{idea-slug}/index`, never re-derives or re-keys the `idea-slug`, and never launches or advances any `bip-plan-*` phase.

## Step 1: Resolve the idea-slug

Reuse `skills/_shared/bip-plan-phase-common.md` §B1 steps 1–2 ONLY, by reference — do not re-inline that logic here and do not edit it:

1. If the prompt/context already names an `idea-slug` that resolves to an ACTIVE index (`blueprint/{idea-slug}/index`, `status: active`), use it directly.
2. Else, `mem_search("blueprint/", project)` for `index` observations. If exactly ONE has `status: active`, adopt it and state which idea was auto-selected.

Do NOT perform §B1 step 3 (mint-fallback). This command never mints a new index — it only reads existing ones. A pure status read is not the mid-chain "client skipped onboarding" case that mint-fallback exists for.

If §B1 step 1–2 do not resolve (ambiguous or no derivable single active index), follow the edge cases below instead of guessing.

## Step 2: Retrieve the index and artifact tokens

`mem_get_observation` the resolved `blueprint/{idea-slug}/index`. For each token in its `planned_artifacts` list, `mem_search("blueprint/{idea-slug}/{token}", project)` to determine whether that artifact exists (done) or not (pending). Do not `mem_get_observation` each artifact's full body — presence/absence is sufficient for this lean view.

## Step 3: Render the lean status view

Render, in plain human-readable form (not the SDD YAML schema):

| Index field | Rendered as |
|---|---|
| `display_name` | Title header |
| `idea_slug` | Identifier line |
| `status` (`active` \| `handed-off`) | Journey-state label |
| `next_recommended_skill` | "Current phase / next action" — a single next step |
| `planned_artifacts` | Checklist, each item marked done or pending |
| `created_at` | Optional "started" metadata line, when present |

This is a checklist, not a status machine: no `artifactPaths`, no `dependencies`, no `applyState`, no `reviewGate`, no `phaseInstructions`, no `blockedReasons`. Blueprint has no engineering gates to report.

## Read-Only Rules

- Never call `mem_save`.
- Never launch, continue, or advance any `bip-plan-*` skill or phase.
- Never re-derive, re-key, or mint an `idea-slug`.
- Never modify `blueprint/{idea-slug}/index` in any way.

## Edge Cases

### 1. No index exists

If `mem_search("blueprint/", project)` returns no index observations at all, do NOT treat this as §B1 step 4 ambiguity and do NOT mint an index. Report plainly that no Blueprint idea has been started yet, and recommend running `bip-plan-onboard`. Make no `mem_save` call.

### 2. Multiple active ideas

If two or more indexes have `status: active` and no slug was named in the prompt, STOP — per §B1 step 4. List the active ideas by `display_name`/`idea_slug` and ask the client which one to report on. Do not render status for any of them yet. Never guess.

### 3. Handed-off (retired) idea

A `status: handed-off` index is reportable ONLY when its `idea-slug` is explicitly named in the prompt/context — it is never auto-selected (§B1 step 2 only considers `status: active`). When explicitly named:
- Render its last-known state.
- Label it clearly as **retired / handed-off**.
- Do NOT present `next_recommended_skill` as an ongoing next step — it no longer applies.

If the only existing index is `handed-off` and no slug is named, do not auto-select it. Report that no active Blueprint idea exists and point to `bip-plan-onboard`, same as the no-index case.

### 4. Malformed or partial index

If the resolved index is missing `planned_artifacts` and/or `next_recommended_skill`, or lacks a `schemaVersion` field entirely (the index has no `schemaVersion` field by design), degrade gracefully:
- Render every field that IS present.
- Explicitly flag each missing/unparseable field (e.g. "planned_artifacts missing — progress unavailable") instead of failing.
- Never crash or error out on absent fields; treat the absence of `schemaVersion` as normal, not fatal.

## Non-Goals

- `bip-plan-status` is NOT a `bipPlanSkillIDs` picker entry and does not register as a `SkillID`.
- It never modifies `blueprint/{idea-slug}/index`.
- It never re-derives or re-keys `idea-slug`.
- It introduces no index schema-versioning.
