---
name: bip-plan-prd-create
description: "Draft a product definition (PRD) from prior discovery artifacts, guided for a non-PM client. Trigger: client is ready to define what to build."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client — not a product manager — turn everything discovered so far into a single product definition: the problem, the goals, what's in scope, what's out of scope, and how success will be measured. This document becomes the source of truth for what gets built next.

## What You Receive

- Optionally, `bip-plan-brief`, `bip-plan-prfaq`, and any `bip-plan-research-*` artifacts.
- The client, ready to shape the product definition.

## Guided Questions

Ask one at a time, and always explain a term the first time it comes up:

1. "Looking back at what we've discussed so far, does the problem and goal still feel right, or has anything changed?"
2. "What's in scope for this first version — the smallest thing that would still be genuinely useful?"
3. "What's explicitly out of scope for now, even if it might come later?"
4. "How will you know this worked, once it's out in the world? Try to describe something observable, not just a feeling."
5. "Is there anything you're unsure about that we should flag as a risk or an open question?"

## What to Do

### Step 1: Pre-populate from prior artifacts

If a `bip-plan-brief` exists, pre-fill the problem and goals sections from it and present them to the client for confirmation rather than asking from scratch. If a `bip-plan-prfaq` or research artifacts exist, use them to enrich scope and success-criteria drafts. Clearly mark any PRD section that has no discovery-artifact source behind it, so the client knows it's a fresh answer rather than a carry-over.

### Step 2: Draft the PRD

Summarize back to the client, in plain prose, a product definition with these sections:
- **Problem**: what's broken or missing today.
- **Goals**: what "solved" looks like.
- **Scope**: what this version covers.
- **Non-goals**: what this version deliberately does not cover.
- **Success criteria**: how you'll know it worked, in observable terms.

Ask the client to confirm or correct each section before finalizing.

### Step 3: Persist the PRD artifact

Once confirmed, save a `bip-plan-prd` artifact containing `problem`, `goals`, `scope`, `non_goals`, and `success_criteria`, plus a `sourced_from` note listing which sections came from a prior artifact and which were answered fresh.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-prd`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the PRD in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not invent scope the client never mentioned or confirmed.
- Do not finalize the PRD without client confirmation of every section.
- Do not describe screens, flows, or visual design here — that belongs to `bip-plan-ux-flows` and `bip-plan-ux-journeys`.
