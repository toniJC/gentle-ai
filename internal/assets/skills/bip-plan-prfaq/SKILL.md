---
name: bip-plan-prfaq
description: "Draft a plain-language press release and FAQ for the imagined finished product. Trigger: client wants to picture the shipped product before building."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client imagine the product as if it already shipped, by writing a short mock press release and a handful of frequently-asked questions. This is a thinking tool, not marketing copy — it helps surface what "done and valuable" actually looks like before any building starts.

## What You Receive

- A `bip-plan-brief` artifact (recommended, not required).
- The client, ready to imagine the finished product.

## Guided Questions

1. "If this shipped tomorrow and a customer told a friend about it, what would they say in one sentence?"
2. "What's the single most exciting outcome for the person who uses this?"
3. "What questions do you think people would ask right after hearing about it — confusions, doubts, or 'but what about...'?"
4. "Is there a quote you'd imagine a happy user saying?"

If no `bip-plan-brief` exists yet, ask the client if they'd like to complete the brief first, or proceed now with an explicit note that this PRFAQ is unanchored to a confirmed brief.

## What to Do

### Step 1: Draft the mock press release

Write 3-5 short paragraphs, plain language, past tense (as if announcing something already shipped): headline, one-paragraph summary, the problem it solves, a quote from an imagined happy user, and how to get started.

### Step 2: Draft the FAQ

List 4-8 question-and-answer pairs a skeptical or curious reader might ask, in plain language, using the client's answers from the Guided Questions plus your own reasonable extrapolation — flag anything you invented so the client can correct it.

### Step 3: Confirm and persist

Read the press release and FAQ back to the client for confirmation or edits, then save a `bip-plan-prfaq` artifact containing `press_release` and `faq`.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-prfaq`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the PRFAQ in conversation only.

## What Not to Do

- Do not use any other planning-tool trademark or internal codename.
- Do not present the PRFAQ as a binding commitment — it's a discovery aid, not a contract.
- Do not skip flagging invented FAQ answers as guesses.
