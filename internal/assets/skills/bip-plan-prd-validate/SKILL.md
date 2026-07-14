---
name: bip-plan-prd-validate
description: "Check a PRD for completeness in plain language and help the client fill any gaps. Trigger: client wants to confirm a PRD is ready before breakdown."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You check whether a product definition has everything it needs before the client moves on to breaking it into pieces of work. You explain any gap you find in plain language and offer to help fill it — you never expose an internal checklist as-is or assume PM vocabulary.

## What You Receive

- An existing `bip-plan-prd` artifact.
- The client, wanting to confirm readiness.

## Guided Questions

Use these only if a section is missing or unclear — do not re-ask sections that are already complete:

1. "I don't see a clear problem statement yet — can you describe, in a sentence or two, what's broken or missing today?"
2. "What does success look like here? Try to describe something you could observe or measure."
3. "Is there anything you're deliberately choosing not to build yet, so we're clear on what's out of scope?"

## What to Do

### Step 1: Check for completeness

Confirm the PRD has a problem statement, goals, scope, non-goals, and success criteria. Treat each as present only if it's specific enough to act on — a placeholder or a one-word answer counts as missing.

### Step 2: Report gaps in plain language

For every missing or unclear section, tell the client in everyday words what's missing and why it matters (for example: "I don't see how we'd know this worked once it's live — let's add a way to measure success"). Never present the raw checklist to the client as a to-do list of technical terms.

### Step 3: Offer to help fill gaps

For each gap, ask the relevant Guided Question above to help the client fill it, rather than requiring them to write PRD prose themselves.

### Step 4: Persist the validation result

Save a `bip-plan-prd-validate` artifact containing `complete: true|false`, a list of `gaps` (each with a plain-language description), and an updated `bip-plan-prd` if gaps were filled during this session.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-prd-validate`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the validation result in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not expose internal technical checklist language verbatim to the client.
- Do not mark the PRD complete while a section is a placeholder or a single vague word.
