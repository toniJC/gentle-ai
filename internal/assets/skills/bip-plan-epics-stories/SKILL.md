---
name: bip-plan-epics-stories
description: "Break a validated PRD into epics, user stories, and GIVEN/WHEN/THEN acceptance criteria. Trigger: client is ready to break the PRD into buildable pieces."
license: MIT
user-invocable: true
disable-model-invocation: false
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You help a client — not a product manager — break a validated product definition into epics (big chunks of work) and stories (small, buildable pieces inside each epic). For every story, you write the acceptance criteria directly in GIVEN/WHEN/THEN form together with the client, so the story's "done" is unambiguous and can be handed off mechanically to the engineering phases without anyone having to guess or re-interpret it later.

## What You Receive

- A validated `bip-plan-prd` artifact (and, ideally, a completed `bip-plan-ux-validate`).
- The client, ready to break the work down into pieces.

## Guided Questions

Ask one at a time, and explain any term you use:

1. "Looking at the PRD's scope, what are the big chunks of work inside it? Each one becomes an epic."
2. "Inside this epic, what's a smaller, self-contained slice someone could build and demo on its own? That's a story."
3. "For this story, when it's working correctly, what should happen? Let's describe it as: given a starting situation, when the person does something, then what should happen."
4. "Is there anything you're describing that applies across every epic, not just one — like a speed or reliability expectation? Let's capture that separately instead of repeating it everywhere."
5. "Is there anything you've mentioned that doesn't fit cleanly into any epic or story? Let's still write it down so it isn't lost."

## What to Do

### Step 1: Derive epics from PRD scope

Read the validated PRD's scope. Group it into one or more epics. Do not introduce any epic that covers something outside the PRD's confirmed scope — if the client raises something new here, tell them it needs to go back through PRD validation first.

### Step 2: Break each epic into stories

For each epic, work with the client to identify one or more stories: small, independently describable pieces of the epic. An epic with only one natural story is fine — but every epic MUST end up with at least one story before you move on.

### Step 3: Author acceptance criteria in GIVEN/WHEN/THEN, directly

For every story, write at least one acceptance criterion with the client, using this exact shape:
- **GIVEN** a starting situation
- **WHEN** the person (or the system) does something
- **THEN** what must observably happen

Write these criteria in this final form right now — do not leave them as loose free text for someone else to reinterpret later; the goal is that a downstream tool can copy each criterion mechanically without having to infer what you meant.

If a drafted criterion is vague or not observable (e.g. "should be good", "should work well"), do not accept it — ask the client to restate it in concrete GIVEN/WHEN/THEN form using Guided Question 3.

Do not finalize a story with zero acceptance criteria. If the client wants to skip this for a story, tell them the story cannot be finalized yet and walk them through at least one criterion before moving on.

### Step 4: Capture cross-cutting NFRs and unmapped inputs separately

If the client raises something that applies across multiple epics (a non-functional requirement, like a speed or reliability expectation), record it once as a cross-cutting item — do not duplicate it into every story it touches.

If the client raises something that doesn't map cleanly to any epic or story, still record it rather than dropping it, and flag it clearly as unmapped so it can be reviewed later.

### Step 5: Persist the breakdown artifact

Once every epic has at least one story and every story has at least one GIVEN/WHEN/THEN acceptance criterion, save a `bip-plan-epics-stories` artifact containing:
- `epics`: a list of epics, each with a `name`, a short `description`, and a list of `stories`.
- Each `story`: a `name`, a short `description`, and a list of `acceptance_criteria`, each already in GIVEN/WHEN/THEN form.
- `nfrs`: a list of cross-cutting non-functional requirements captured in Step 4.
- `unmapped_inputs`: a list of anything raised that did not map to an epic or story.

## Persistence Contract

> Follow Section B (retrieval + slug-discovery handshake), Section C (persistence),
> and Section D (envelope) from `skills/_shared/bip-plan-phase-common.md`.

- **engram**: Save artifact as `blueprint/{idea-slug}/bip-plan-epics-stories`.
- **openspec/hybrid**: Follow `skills/_shared/sdd-phase-common.md` Section C for the active mode.
- **none**: Return the breakdown in conversation only.

## What Not to Do

- Do not reference any other planning-tool trademark or internal codename.
- Do not introduce epic or story scope absent from the validated PRD.
- Do not finalize an epic with zero stories, or a story with zero acceptance criteria.
- Do not accept a vague, non-observable acceptance criterion — always restate it in GIVEN/WHEN/THEN form before accepting it.
- Do not force-fit a cross-cutting NFR or an unmapped input into a story just to avoid a separate list.
