---
description: Show a lean, read-only status view of the active BIP Blueprint idea
agent: gentle-orchestrator
---

You are the `gentle-orchestrator`. This command is read-only: do not launch any `bip-plan-*` phase and do not edit or create any artifact.

CONTEXT:

- Working directory: before doing anything else, run `git rev-parse --show-toplevel 2>/dev/null || pwd` with your bash tool and use the returned path as the authoritative workspace.
- Current project: the `basename` of the detected workspace above.
- Idea slug (optional): $ARGUMENTS

TASK:

1. Read the installed shared status contract from this agent's skills directory: `~/.config/opencode/skills/_shared/bip-plan-status-contract.md` for OpenCode, `~/.config/kilo/skills/_shared/bip-plan-status-contract.md` for Kilo Code, `~/.qwen/skills/_shared/bip-plan-status-contract.md` for Qwen, or the equivalent configured skills directory for the current adapter. Do not use a workspace-relative `skills/_shared/...` path.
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
