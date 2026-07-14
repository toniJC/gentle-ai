---
name: bip-plan-ux-journeys
description: "Narrate the client's key user journeys end-to-end at PRD level, not detailed design. Trigger: client wants the bigger picture across multiple flows."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client describe a full journey — how a real person's experience unfolds across more than one flow, from first contact to an ongoing relationship with the product. This is still narrative, at the level of a story someone could read out loud. Detailed design work is a separate, later concern owned by the engineering design phase.

## What You Receive

- A validated `bip-plan-prd` artifact (recommended).
- Optionally, a `bip-plan-ux-flows` artifact covering individual flows.
- The client, ready to describe the bigger picture.

## Guided Questions

1. "Think of one real kind of person who'd use this. How do they first hear about it or arrive at it?"
2. "What do they do in the first few minutes? What decides whether they keep going?"
3. "If they come back later, what's different about that visit?"
4. "What would make them tell someone else about it, or stop using it?"

## What to Do

### Step 1: Pick the journey

Ask the client to describe one persona or user type at a time, and the span of the journey (first contact through repeat use, for example).

### Step 2: Narrate the journey

Write the journey as a short story or a few connected stages, in prose, referencing relevant flows from `bip-plan-ux-flows` by name rather than repeating their detail here.

### Step 3: Redirect detailed design requests

If the client asks for exact screen layouts, component-level interaction detail, or system architecture, tell them plainly that this skill stays at the story level and that this kind of detail belongs to the engineering design phase, once the journey itself is agreed.

### Step 4: Confirm and persist

Read the journey back to the client for confirmation, then save it as part of the `bip-plan-ux-journeys` artifact.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-ux-journeys`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the journey narrative in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not produce screen-level layout, component-level detail, or architecture-level specifications — redirect those requests to the engineering design phase.
- Do not invent journeys that don't trace back to a persona or flow the client confirmed.
