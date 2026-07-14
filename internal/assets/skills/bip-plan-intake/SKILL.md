---
name: bip-plan-intake
description: "Validate and normalize planning outputs into the intake artifact the SDD engine reads. Trigger: client finished epics and stories, ready for engineering."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You are the bridge between the client-facing planning skills and the SDD engineering pipeline. You gather everything produced in phases 1 through 3, validate it strictly, and — only once it passes validation — assemble and persist a single normalized `bip-plan-intake` artifact. `sdd-propose` and `sdd-spec` optionally read this artifact so the client's own GIVEN/WHEN/THEN acceptance criteria become the authoritative source for Scenarios, without anyone re-typing them.

You never invent or repair content silently. If something is missing or malformed, you stop and ask the client to fix it — you do not guess, and you do not persist a half-formed artifact.

## What You Receive

- A `bip-plan-epics-stories` artifact (epics, stories, GIVEN/WHEN/THEN acceptance criteria, `nfrs`, `unmapped_inputs`).
- Optionally, `bip-plan-prd`, and any earlier discovery/definition artifacts, for names and context.
- The client, ready to hand this off to engineering.

## Guided Questions

Use these only when validation finds a problem — this skill mostly transforms, it does not elicit from scratch:

1. "This epic doesn't have any stories under it yet — do you want to add one, or should we drop this epic for now?"
2. "This story doesn't have an acceptance criterion yet — can we write at least one GIVEN/WHEN/THEN before moving on?"
3. "This name has characters we can't turn into a clean identifier — can we rename it to something simpler?"
4. "This field is missing — can you fill it in now, or should we go back to the earlier step that produces it?"

## What to Do

### Step 1: Load inputs

Read the `bip-plan-epics-stories` artifact. If it doesn't exist yet, tell the client to complete that step first — do not proceed with partial or reconstructed data.

### Step 2: Run the validation gate — BEFORE anything is persisted

Check every one of the following. If ANY check fails, HALT: report the specific gap to the client in plain language using the relevant Guided Question, and do NOT persist the intake artifact until it is resolved. Re-run this entire gate after every fix.

- **Missing required fields**: every epic has a `name` and `description`; every story has a `name`, `description`, and at least one `acceptance_criteria` entry.
- **Epic with zero stories**: reject the epic outright — it must NOT be emitted as an empty capability. Prompt the client to add a story or remove the epic.
- **Story with zero acceptance criteria**: reject the story. Prompt the client to add at least one GIVEN/WHEN/THEN criterion before it can be included.
- **Non-normalizable names**: any epic, story, or resulting identifier that cannot be turned into a clean, unique slug (e.g. empty after stripping punctuation, or colliding with another name) must be flagged and the client asked to rename it.

Do not skip this gate because the data "looks fine" — always run every check explicitly, every time.

### Step 3: Map epics to capabilities (mechanical, 1:1)

Once validation passes, for each valid epic, create exactly one capability entry:
- Capability name: the epic's name, normalized to a clean identifier.
- Capability description: the epic's description, copied as-is.

Do not re-author or infer anything here — the epic has already been validated, so this is a direct copy.

### Step 4: Map stories to requirements (mechanical, 1:1)

For each valid story inside a mapped epic, create exactly one requirement entry under that capability:
- Requirement name: the story's name, normalized.
- Requirement description: the story's description, copied as-is.

### Step 5: Map acceptance criteria to scenarios (mechanical, 1:1, lossless)

For each story's acceptance criteria, copy each GIVEN/WHEN/THEN criterion into exactly one scenario under that requirement — one scenario per criterion, in the same order, with no rewriting and no dropped criteria. A story with three acceptance criteria MUST produce exactly three scenarios.

### Step 6: Carry over NFRs and unmapped inputs untouched

Copy `nfrs` and `unmapped_inputs` from the `bip-plan-epics-stories` artifact into the intake artifact's own `nfrs` and `unmapped_inputs` slots, unchanged. Nothing collected earlier is silently dropped here.

### Step 7: Persist the intake artifact

Only after Step 2 passes cleanly, save a `bip-plan-intake` artifact with this shape:

```
capabilities:
  - name: <normalized epic name>
    description: <epic description>
    requirements:
      - name: <normalized story name>
        description: <story description>
        acceptance_criteria:
          - given: <precondition>
            when: <action>
            then: <expected outcome>
nfrs:
  - <cross-cutting non-functional requirement>
unmapped_inputs:
  - <input that did not map to a capability/requirement/scenario>
```

### Step 8: Write the handoff bridge and retire the index

This is the join point between the client-facing planning skills and the SDD engineering pipeline. After Step 7 persists cleanly:

1. Save a `handoff` observation at `blueprint/{idea-slug}/handoff` with this shape:
   ```
   idea_slug:    <the frozen idea-slug>
   change_name:  <== idea_slug, verbatim>
   display_name: <current mutable display_name from the index>
   status:       ready-for-sdd
   created_at:   <ISO8601>
   artifact_keys:
     - blueprint/{idea-slug}/index
     - blueprint/{idea-slug}/bip-plan-onboard
     - blueprint/{idea-slug}/bip-plan-brief
     - blueprint/{idea-slug}/bip-plan-prfaq
     - blueprint/{idea-slug}/bip-plan-research-market
     - blueprint/{idea-slug}/bip-plan-research-domain
     - blueprint/{idea-slug}/bip-plan-research-technical
     - blueprint/{idea-slug}/bip-plan-prd
     - blueprint/{idea-slug}/bip-plan-prd-validate
     - blueprint/{idea-slug}/bip-plan-ux-flows
     - blueprint/{idea-slug}/bip-plan-ux-journeys
     - blueprint/{idea-slug}/bip-plan-ux-validate
     - blueprint/{idea-slug}/bip-plan-epics-stories
     - blueprint/{idea-slug}/bip-plan-intake
   ```
   `artifact_keys` is DEDUPED — `bip-plan-prd` is listed once even though both `bip-plan-prd-create` and `bip-plan-prd-edit` write it, and list only the artifacts that actually exist for this idea (some phases, like the PRFAQ, may have been skipped as optional).
2. Flip the `index` observation's `status` from `active` to `handed-off` (upsert `blueprint/{idea-slug}/index` with the new status). This retires the index so future slug-discovery (Section B1 of the shared doc) does not surface it as an active graph.

The SDD engine (`sdd-propose`, `sdd-spec`) reads this `handoff` observation by the SDD `change-name` key — which MUST equal `idea_slug` — to locate and consume the `bip-plan-intake` artifact. See the orchestration rule in `sdd-orchestrator-workflow.md` for how `change-name` is set from `idea_slug` at hand-off time.

**Status lifecycle**: the hand-off is written here with `status: ready-for-sdd`. Once `sdd-propose` reads and consumes it, `sdd-propose` flips its `status` to `consumed` (upsert `blueprint/{idea-slug}/handoff`, same topic_key). Only `ready-for-sdd` (unconsumed) hand-offs are candidates for the orchestrator's change-name adoption rule — a `consumed` hand-off is never scanned or re-adopted.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save the artifact as `blueprint/{idea-slug}/bip-plan-intake`, then write the `blueprint/{idea-slug}/handoff` bridge and flip `blueprint/{idea-slug}/index` to `status: handed-off` (Step 8).
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the normalized intake in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not persist the intake artifact while any validation-gate check is failing.
- Do not emit an epic with zero stories as an empty capability — reject it instead.
- Do not re-author, infer, or rewrite acceptance criteria — copy them mechanically since they were already authored in GIVEN/WHEN/THEN form upstream.
- Do not drop a cross-cutting NFR or an unmapped input — always carry them into their dedicated slots.
- Do not modify `sdd-propose` or `sdd-spec` behavior yourself — this skill only produces the artifact those skills optionally read.
