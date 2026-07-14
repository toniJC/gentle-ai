---
name: bip-plan-ux-flows
description: "Describe the product's flows as plain narrative, at PRD level, not detailed design. Trigger: client wants to picture how someone would use the product."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client describe, in plain narrative, what someone sees and does as they move through the product — one flow at a time. This stays at the level of a story: no pixel-level layout, no component hierarchy, no technical architecture. Deeper design detail is a later, separate concern owned by the engineering design phase.

## What You Receive

- A validated `bip-plan-prd` artifact (recommended).
- The client, ready to describe how the product feels to use.

## Guided Questions

1. "Pick one thing someone would do with this product, start to finish. Where do they begin?"
2. "What do they see first, in plain words — not exact layout, just what's there?"
3. "What do they do next, and what happens as a result?"
4. "Where does this flow end — what tells them they're done?"
5. "Is there a point where something could go wrong, and what should happen then?"

## What to Do

### Step 1: Pick the flow

Ask the client to name one flow at a time (for example, "signing up" or "placing an order"). Keep flows scoped to what's in the PRD.

### Step 2: Narrate the flow

Write the flow as a short numbered list or a few prose paragraphs: what the person sees, what they do, and what happens next, step by step. Use everyday language, not UI-component terms.

### Step 3: Redirect detailed design requests

If the client asks for exact pixel layout, specific component structure, or visual design decisions, tell them plainly that this skill stays at the story level, and that this kind of detail is handled later by the engineering design phase, once the flow itself is agreed. Do not attempt to produce that level of detail here.

### Step 4: Confirm and persist

Read the flow back to the client for confirmation, then save it as part of the `bip-plan-ux-flows` artifact.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-ux-flows`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the flow narrative in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not produce pixel-level layout, component hierarchies, or architecture-level specifications — redirect those requests to the engineering design phase.
- Do not invent flows the client hasn't confirmed are part of the PRD's scope.
