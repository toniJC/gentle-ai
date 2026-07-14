---
name: bip-plan-ux-validate
description: "Check UX flows and journeys for gaps in plain language, staying at PRD level. Trigger: client wants to confirm the UX narrative is ready."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You check whether the client's flows and journeys cover the product's PRD scope well enough to move forward, and you explain any gap in plain language. You stay at the story level throughout — you never ask for or produce pixel-level or component-level detail, since that belongs to the engineering design phase.

## What You Receive

- A validated `bip-plan-prd` artifact.
- `bip-plan-ux-flows` and/or `bip-plan-ux-journeys` artifacts.
- The client, wanting to confirm readiness.

## Guided Questions

Use these only where a gap is found:

1. "Looking at the PRD's scope, is there a part of it we haven't described a flow or journey for yet?"
2. "Is there a step in this flow where it's unclear what happens next?"
3. "Is there a moment where something could go wrong that we haven't described?"

## What to Do

### Step 1: Compare against PRD scope

Check whether every in-scope area of the PRD has at least one corresponding flow or journey. Note anything in scope that has no narrative yet.

### Step 2: Check narrative completeness

For each existing flow or journey, check that it has a clear start, a clear end, and no unexplained jump between steps.

### Step 3: Report gaps in plain language

Tell the client what's missing or unclear, in everyday words, and ask the relevant Guided Question to help fill it. If the client asks you to add detailed design specification instead of a narrative fix, redirect them: that level of detail is handled later by the engineering design phase.

### Step 4: Persist the validation result

Save a `bip-plan-ux-validate` artifact containing `complete: true|false` and a list of `gaps` (each a plain-language description), plus any updated flow or journey narrative confirmed during this session.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-ux-validate`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the validation result in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not require or produce pixel-level, component-level, or architecture-level detail — redirect those requests to the engineering design phase.
- Do not mark the UX narrative complete while an in-scope PRD area has no flow or journey at all.
