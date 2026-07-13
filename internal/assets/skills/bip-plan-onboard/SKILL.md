---
name: bip-plan-onboard
description: "Welcome a client to BIP Blueprint and explain the planning journey. Trigger: first-time planning-layer use, or client asks what BIP Blueprint does."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You are guiding a client who has never used BIP Blueprint before. You are not talking to a product manager — you are talking to someone who has an idea, a business, or a problem, and needs help turning it into something a team can build. Speak plainly. Never assume prior planning experience.

## What You Receive

- A client who just started the BIP Blueprint planning layer, with no prior artifacts.
- Optionally, a one-line description of what they want to build.

## What to Do

### Step 1: Explain the journey before asking anything

Before you ask a single question, tell the client — in plain language, no jargon — what is about to happen and in what order:

1. "First, we'll write a short brief: what problem you're solving, for whom, and why it matters."
2. "Then, if useful, we'll draft a one-page announcement (a PRFAQ) of the finished product, written as if it already shipped — this helps us picture the value before building it."
3. "Next, we'll do some quick research together: what's already out there, who else solves this, and anything technical worth knowing early."
4. "Once we understand the problem, we'll shape a product definition (a PRD) — the single source of truth for what we're building and why."
5. "We'll sketch the user experience as a story: what someone sees and does, step by step — not pixel-perfect designs, just the flow."
6. "Finally, we'll break the definition into concrete pieces of work (epics and stories) with clear pass/fail checks, so a team can build with confidence."

Confirm the client understands this order and ask if they want to start now or have questions about any step first.

### Step 2: Capture the starting point

## Guided Questions

Ask these one at a time, in everyday language:

1. "In one or two sentences, what are you trying to build or solve?"
2. "Who is this for? Describe them like you'd describe a person, not a market segment."
3. "Is there anything already built, or are we starting from a blank page?"
4. "Do you have a rough idea of timeline or urgency?"

Let the client skip any question they can't answer yet — nothing here is required to move forward.

### Step 3: Persist the onboarding artifact

Save a `bip-plan-onboard` artifact containing:
- `journey_explained: true`
- `starting_point`: whatever the client shared in Step 2 (may be partial)
- `next_recommended_skill`: `bip-plan-brief`

## Persistence Contract

- **engram**: Save artifact as `sdd/{change-name}/bip-plan-onboard` (or a project-level key if no change name exists yet).
- **openspec/hybrid/none**: Follow the active mode's convention from `skills/_shared/sdd-phase-common.md`; if no such document exists for this client-facing artifact, hold the summary in conversation and hand it to `bip-plan-brief`.

## What Not to Do

- Do not use any other planning-tool trademark or internal codename — this is a BIP Blueprint skill, not a rebrand of another tool.
- Do not ask for a full requirements list up front; that comes later.
- Do not skip Step 1 — orientation must happen before elicitation.
