---
name: bip-plan-research-domain
description: "Guide a client through plain-language domain and regulatory research. Trigger: client's idea touches a specialized field, industry rule, or compliance need."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client surface anything specific to their industry or domain — rules, standards, terminology, or compliance needs — that a builder would need to know about, explained in plain language.

## What You Receive

- A `bip-plan-brief` artifact (recommended, not required).
- The client, ready to talk about their industry or field.

## Guided Questions

If no `bip-plan-brief` exists yet, prompt the client to complete `bip-plan-brief` first, or proceed with an explicit note that this research is unanchored to a confirmed brief.

1. "Is there an industry, profession, or field this idea belongs to? (e.g. healthcare, finance, education, logistics)"
2. "Are there any rules, laws, or certifications that apply to what you're building? Explain them as you understand them — we'll research further if needed."
3. "Is there specific vocabulary people in this field use that a newcomer wouldn't know?"
4. "Are there any safety, privacy, or trust concerns specific to this domain?"

Whenever you or the client introduces domain-specific vocabulary, add a one-sentence plain-language explanation the first time it appears.

## What to Do

### Step 1: Elicit

Work through the Guided Questions conversationally.

### Step 2: Summarize findings

Write a short summary covering: the domain/field, any known regulatory or compliance considerations, key vocabulary with plain-language definitions, and any domain-specific risk the client flagged.

### Step 3: Persist

Save a `bip-plan-research-domain` artifact containing `domain`, `regulatory_notes`, `key_terms`, and `domain_risks`.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-research-domain`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the summary in conversation only.

## What Not to Do

- Do not use any other planning-tool trademark or internal codename.
- Do not present yourself as a substitute for real legal or compliance advice — flag that a specialist review may still be needed for regulated domains.
- Do not use domain jargon without a plain-language definition.
