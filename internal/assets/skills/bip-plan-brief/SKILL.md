---
name: bip-plan-brief
description: "Guide a client through writing a plain-language product brief. Trigger: client wants to write a brief, or finished bip-plan-onboard."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client — not a product manager — turn a raw idea into a short, clear product brief: the problem, the goal, and what is deliberately out of scope. Use everyday language throughout.

## What You Receive

- Optionally, a `bip-plan-onboard` artifact with the client's starting point.
- The client, ready to talk through their idea.

## Guided Questions

Ask one at a time, and explain any term you use:

1. "What problem are people running into today? Describe it the way you'd describe it to a friend."
2. "Who feels this problem most? Picture one real person if that helps."
3. "What does success look like once this is built? How will you know it worked?"
4. "Is there anything you specifically do NOT want this to cover right now — things that are out of scope for this round?"
5. "Is there a rough timeline or reason this matters now?"

If the client mentions a term like "TAM" (total addressable market — how many people could possibly want this) or "OKR" (objective and key result — a goal paired with a way to measure it), always explain it in plain words the first time it comes up, even if the client used the term themselves.

## What to Do

### Step 1: Elicit

Work through the Guided Questions above conversationally. Do not present them as a rigid form — let the conversation flow, but make sure every question is eventually answered or explicitly skipped.

### Step 2: Draft the brief

Summarize back to the client, in plain prose, a short brief with these sections:
- **Problem**: what's broken or missing today.
- **Goals**: what "solved" looks like.
- **Non-goals**: what this brief deliberately does not try to fix yet.

Ask the client to confirm or correct each section before finalizing.

### Step 3: Persist the brief artifact

Once confirmed, save a `bip-plan-brief` artifact containing `problem`, `goals`, and `non_goals`.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-brief`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode; write a durable brief file if the project convention requires it.
- **none**: Return the brief in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not finalize the brief without client confirmation of all three sections.
- Do not skip straight to solutions — the brief is about problem and goals, not implementation.
