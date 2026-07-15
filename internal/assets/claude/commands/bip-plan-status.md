---
description: Show a lean, read-only status view of the active BIP Blueprint idea
---

Show a lean, read-only status view of the active BIP Blueprint planning idea. This command is read-only: do not launch any `bip-plan-*` phase and do not edit or create any artifact.

CONTEXT:

- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Idea slug (optional): $ARGUMENTS

TASK:

1. Read `~/.claude/skills/_shared/bip-plan-status-contract.md` and follow it.
2. Resolve the idea-slug using `bip-plan-phase-common.md` §B1 steps 1–2 only, as referenced by the contract. Never perform step-3 mint-fallback and never guess between multiple active ideas.
3. Retrieve the resolved `blueprint/{idea-slug}/index` and its `planned_artifacts` presence, per the contract.
4. Render the lean status view: title, identifier, journey-state label, current phase / next action, and the done/pending artifact checklist.

READ-ONLY RULES:

- Do not create, update, or delete any Engram observation.
- Do not call `mem_save`.
- Do not launch, continue, or advance any `bip-plan-*` skill.
- Do not re-derive or re-key the `idea-slug`.
- If no active idea can be resolved, report that plainly and recommend `bip-plan-onboard` — do not mint an index.
- If multiple active ideas exist and none was named, ask the client which one and STOP. Do not guess.
