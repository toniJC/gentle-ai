---
name: bip-plan-prd-edit
description: "Guide a client through revising an existing PRD section and re-flag validation gaps. Trigger: client wants to change part of an already-drafted PRD."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client revise a section of an existing product definition without starting over, and you make sure any downstream checks that depended on the old wording get re-checked. You are not talking to a product manager — keep every question in plain language.

## What You Receive

- An existing `bip-plan-prd` artifact.
- Optionally, a prior `bip-plan-prd-validate` result noting known gaps.
- The client, wanting to change one or more sections.

## Guided Questions

1. "Which part of the PRD do you want to change — problem, goals, scope, non-goals, or success criteria?"
2. "What would you like it to say instead?"
3. "Why is this change needed — did something new come up, or was the original wrong?"

## What to Do

### Step 1: Locate and confirm the target section

Read back the current wording of the section the client wants to change, so there's no ambiguity about what's being edited.

### Step 2: Apply the guided edit

Update only the requested section, in plain prose, and read the new wording back to the client for confirmation.

### Step 3: Re-flag affected validation

If the edited section is scope, non-goals, or success criteria, explicitly tell the client that `bip-plan-prd-validate` should be re-run before moving to `bip-plan-epics-stories`, since coverage may now be incomplete. Note the specific reason (for example: "you changed scope, so success-criteria coverage should be re-checked").

### Step 4: Persist the updated PRD

Save the updated `bip-plan-prd` artifact with the edited section, plus an `edit_note` describing what changed and why, and a `revalidation_recommended: true` flag when Step 3 applies.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Update artifact at `blueprint/{idea-slug}/bip-plan-prd`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the updated PRD in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not silently change sections the client didn't ask to change.
- Do not skip re-flagging validation when scope, non-goals, or success criteria were touched.
