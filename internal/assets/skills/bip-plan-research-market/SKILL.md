---
name: bip-plan-research-market
description: "Guide a client through quick, plain-language market research. Trigger: client wants to know who else solves this problem, or finished the brief."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client understand, in plain terms, who else is solving the problem described in the brief and roughly how big the opportunity is — without requiring any market-research background.

## What You Receive

- A `bip-plan-brief` artifact (recommended, not required).
- The client, ready to talk about competitors and market size.

## Guided Questions

If no `bip-plan-brief` exists yet, prompt the client to complete `bip-plan-brief` first, or proceed with an explicit note that this research is unanchored to a confirmed brief.

1. "Do you know of any other product, service, or workaround people use today for this problem?"
2. "Roughly how many people or businesses do you think could want this? A rough guess is fine — we're not aiming for a precise number."
3. "Is there anything that makes your approach different from what's already out there?"
4. "Are there any trends (regulatory, technological, cultural) that make this a good — or risky — time to build this?"

When you calculate or discuss an estimate of "how many people could possibly want this," call it exactly that in plain words the first time, rather than assuming the client already knows the shorthand for it.

## What to Do

### Step 1: Elicit

Work through the Guided Questions conversationally.

### Step 2: Summarize findings

Write a short summary covering: known alternatives, a rough size-of-opportunity estimate (explicitly labeled as a rough guess if no hard data exists), and any differentiator the client mentioned.

### Step 3: Persist

Save a `bip-plan-research-market` artifact containing `alternatives`, `opportunity_estimate`, and `differentiators`.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-research-market`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the summary in conversation only.

## What Not to Do

- Do not use any other planning-tool trademark or internal codename.
- Do not present rough guesses as verified data — always label estimates as estimates.
- Do not require the client to already know research terminology.
