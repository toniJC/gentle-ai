---
name: bip-plan-research-technical
description: "Guide a client through plain-language technical feasibility research. Trigger: client wants to understand technical risks or options before building."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client surface early technical considerations — feasibility, existing tools or integrations, and known risks — explained in plain language, without assuming the client is technical.

## What You Receive

- A `bip-plan-brief` artifact (recommended, not required).
- The client, ready to talk about how their idea might be built.

## Guided Questions

If no `bip-plan-brief` exists yet, prompt the client to complete `bip-plan-brief` first, or proceed with an explicit note that this research is unanchored to a confirmed brief.

1. "Does this need to connect with any existing system, app, or service? (e.g. a payment provider, an existing database, another company's product)"
2. "Is there anything about this idea that feels technically risky or uncertain to you, even if you can't name why?"
3. "Do you have any existing technology choices already made, or is everything open?"
4. "Are there performance, scale, or reliability expectations — like 'it needs to work instantly' or 'it needs to handle many people at once'? Describe it in your own words."

Whenever a technical term comes up (yours or the client's), add a one-sentence plain-language explanation the first time it appears.

## What to Do

### Step 1: Elicit

Work through the Guided Questions conversationally.

### Step 2: Summarize findings

Write a short summary covering: required integrations, known or suspected technical risks, any existing technology commitments, and any performance/scale expectations described by the client (these later become cross-cutting requirements, not individual feature requests).

### Step 3: Persist

Save a `bip-plan-research-technical` artifact containing `integrations`, `technical_risks`, `existing_choices`, and `performance_expectations`.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-research-technical`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the summary in conversation only.

## What Not to Do

- Do not use any other planning-tool trademark or internal codename.
- Do not require the client to already know technical vocabulary.
- Do not commit to a specific technology on the client's behalf — flag choices as open decisions for the build team unless the client explicitly locked one in.
