<div align="center">

<h1>BIP Agent</h1>

<p><strong>From a business idea to reviewed code — with one thread that connects everything.</strong></p>

<p>
<img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT">
<img src="https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white" alt="Go 1.24+">
<img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platform">
<img src="https://img.shields.io/badge/distribution-source%20only-informational" alt="Source only">
</p>

</div>

---

## What BIP Agent Is

BIP Agent is a **methodology layer** that mounts on top of the AI coding agents you already use (Claude Code, Cursor, OpenCode, and 13 more) and imposes a disciplined process on them: from the business problem to specifications, from specifications to implementation, and from implementation to adversarial review before deployment.

It is **not** another code autocompleter. It ships as a single binary (`bip-ai`) and turns whatever agent you run into one with persistent memory, a Spec-Driven Development workflow, a client-facing planning layer, adversarial review, curated skills, and a teaching persona.

**Core idea:** the AI executes; the person directs; BIP Agent provides the method that connects the two.

**Before**: "I installed Claude Code / OpenCode / Cursor, but it's just a chatbot that writes code."

**After**: your agent now has a method — planning, memory, spec-driven workflow, and a review that tries to break the code, not approve it.

---

## The Full Pipeline — idea to reviewed code

Most tools start at implementation. BIP Agent covers the **whole chain**, not just one link:

```
BUSINESS IDEA
      │  BIP Blueprint  (discovery → PRD → epics → user stories)
      ▼
SPECIFICATION  ───────────►  [intake bridge: validation + deterministic translation]
      │  SDD  (propose → specify → design → tasks)
      ▼
IMPLEMENTATION
      │  Test-driven development (the test is written first)
      ▼
ADVERSARIAL REVIEW
      │  Judgment-Day (dual blind judge)  +  4R review
      ▼
DEPLOYED, VERIFIED CODE
```

Every link leaves a record: why it was built, which requirement it satisfies, who reviewed it, and what was verified. That traceability is auditable end to end.

---

## The Pillars

### SDD — Spec-Driven Development

The core engine. Every change flows through eight traceable phases: **Explore → Propose → Specify → Design → Tasks → Implement → Verify → Archive**. The result: every line of code can be traced back to the business requirement that originated it.

### BIP Blueprint — the front planning layer

The differentiator. It covers what happens **before** implementation, guiding a client — even a non-technical one, in self-service mode — from a raw idea to buildable specifications, across four phases:

1. **Discovery** — product brief, PR/FAQ, market/domain/technical research.
2. **Definition** — Product Requirements Document (create, edit, validate) and UX specification.
3. **Breakdown** — epics and user stories with clear acceptance criteria.
4. **Intake bridge** — validates and translates everything into the SDD engine with no loss of information.

The **deterministic translation** is the key — it connects business language to engineering mechanically: epic → capability, user story → requirement, acceptance criterion → verifiable scenario. A validation filter rejects malformed input (an epic with no stories, a story with no acceptance criteria) before it contaminates the build. It is **14 specialized skills** working in a chain.

### Judgment-Day — dual blind-judge adversarial review

Two independent reviewers analyze the real code with the goal of **refuting** it, not approving it. Only what neither can break survives. This is the quality gate that catches what a green test suite hides.

### 4R Review — four specialized lenses

Every review can be approached from four angles: **Risk** (security, data exposure), **Resilience** (failures, recovery), **Readability** (clarity, maintainability), and **Reliability** (behavior, tests, regressions).

### Persistent Memory (Engram)

Context survives across sessions: architecture decisions, conventions, bug fixes, and discoveries are recorded and recalled automatically. Knowledge is not lost when the session closes.

### Multi-agent orchestration (agent-teams)

A coordinator delegates the real work to specialized sub-agents — exploration, implementation, review — keeping the thread thin and avoiding context overload.

---

## 16 Supported Agents

One method over many agents, with no single-vendor lock-in.

| Agent               |         Delegation Model         | Key Feature                                                     |
| ------------------- | :------------------------------: | --------------------------------------------------------------- |
| **Claude Code**     |         Full (Task tool)         | Sub-agents, output styles                                       |
| **OpenCode**        |    Full (multi-mode overlay)     | Per-phase model routing                                         |
| **Kilo Code**       |    Full (multi-mode overlay)     | OpenCode-compatible config in `~/.config/kilo`                  |
| **Gemini CLI**      |       Full (experimental)        | Custom agents in `~/.gemini/agents/`                            |
| **Cursor**          |     Full (native subagents)      | 10 SDD agents in `~/.cursor/agents/`                            |
| **VS Code Copilot** |        Full (runSubagent)        | Parallel execution                                              |
| **Codex**           |            Solo-agent            | CLI-native, TOML config                                         |
| **Windsurf**        |            Solo-agent            | Plan Mode, Code Mode, native workflows                          |
| **Antigravity**     |   Solo-agent + Mission Control   | Built-in Browser/Terminal sub-agents                            |
| **Kimi Code**       |   Full (native custom agents)    | Modular prompt templates in `~/.kimi`                           |
| **Kiro IDE**        |     Full (native subagents)      | Native `~/.kiro/agents/` + steering orchestration               |
| **Qwen Code**       |     Full (native sub-agents)     | Slash commands, `~/.qwen/commands/`, `auto_edit` mode           |
| **OpenClaw**        |            Solo-agent            | Workspace-first `AGENTS.md` / `SOUL.md` with global MCP config  |
| **Trae**            |            Solo-agent            | Desktop app by ByteDance; `~/.trae/skills/` + OS-specific rules |
| **Pi**              | Full (package-managed subagents) | First-class `gentle-pi` harness with Pi-native persona/models, SDD, and Engram memory |
| **Hermes**          |         Detect-only              | YAML MCP config, SOUL.md persona; install manually first        |

---

## Quick Start

BIP Agent is distributed as **source only**. Self-update is off, so "updating" means pulling the latest commit and rebuilding.

```bash
git clone git@github.com:toniJC/bip-agent.git
cd bip-agent
go build -o bip-ai ./cmd/gentle-ai
# place bip-ai on your PATH
```

Requires **Go 1.24+**. To update later, `git pull` and re-run the `go build` command above.

### After install: project-level setup

Once your agents are configured, open your AI agent in a project and run these to register the project context:

| Command                          | What it does                                                                | When to re-run                                                                 |
| -------------------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| `/sdd-init`                      | Detects stack, testing capabilities, activates Strict TDD Mode if available | When your project adds/removes test frameworks, or first time in a new project |
| `bip-ai skill-registry refresh`  | Scans installed skills and project conventions, builds the registry         | After installing/removing skills, or first time in a new project               |

These are **not required** for basic usage. The SDD orchestrator runs `/sdd-init` automatically if it detects no context. Startup hooks normally keep the skill registry fresh for agents that support them (Codex, Claude Code, OpenCode, and Pi via `gentle-pi`).

Run `bip-ai doctor` at any time for a read-only health check of your ecosystem (tool binaries, `state.json`, Engram reachability, disk space).

<details>
<summary><strong>Alternative install and scope options</strong></summary>

## Install

By default, `bip-ai install` writes agent-scoped files to each selected agent's global config directory. To keep the stack isolated to one project, run:

```bash
bip-ai install --scope=workspace
```

Workspace scope applies to selected agents for agent-scoped files such as system prompts, skills, SDD agents, and persona files. Global-only integrations remain global by design.

To install the BIP Blueprint planning layer for a specific agent:

```bash
bip-ai install --components bip-plan --agents claude-code --scope global
```

</details>

---

## Core Workflow

1. **Install and configure.** Run the installer, select the agents and components you want, then open your agent in a project.
2. **Plan when it helps.** SDD is optional for substantial work. Its artifacts can live in **Engram** for cross-session memory, **OpenSpec** for versioned files, or **hybrid** for both.
3. **Build with discipline.** `/sdd-init` detects project testing capabilities; when Strict TDD is active, SDD apply works test-first. SDD verify audits RED/GREEN evidence and runs verification. Agents that support delegation use focused subagents instead of one growing conversation.
4. **Review one candidate.** After implementation, bounded native review freezes the candidate and issues one content-bound receipt. Commit, push, and PR validate that same receipt. Releases validate native authority and its receipt, unless the protected-main fast path has the exact tag/current `origin/main` SHA, exact-SHA successful CI, a remote-head recheck, and no fresh risk.

> **Trust what the system can derive, not agent narration.** [Chapter 21 — Verifiable Trust](https://the-amazing-gentleman-programming-book.vercel.app/en/book/Chapter21_Verifiable-Trust) explains the mental model: agents assess the candidate; native authority and delivery gates independently derive what may be trusted.

5. **Upgrade, then sync.** Refresh the binary and the managed agent assets together:

   ```bash
   gentle-ai upgrade
   gentle-ai sync
   ```

### Review a focused staged candidate

For a monorepo or shared worktree, explicitly review exactly what is in the Git index:

```bash
git add apps/my-service
git diff --cached
gentle-ai review start --projection staged
```

The staged projection freezes the **complete existing index**, including all previously staged paths. It starts review but does not itself issue an approved receipt; unstaged and untracked worktree content is excluded. The default `workspace` projection remains the complete workspace review, and an existing authority is never auto-converted between projections. See the [review authority threat model](docs/review-authority-threat-model.md) for delivery and base-ref details.

### Backups

Every install, sync, and upgrade automatically snapshots your config files. Backups are **compressed** (tar.gz), **deduplicated** (identical configs are not re-backed up), and **auto-pruned** (keeps the 5 most recent). Pin important backups via the TUI (`p` key) to protect them from pruning.

See [Backup & Rollback Guide](docs/rollback.md) for details.

---

## Key Features You Should Know About

### OpenCode SDD Profiles

Assign different AI models to different SDD phases — a powerful model for design, a fast one for implementation, a cheap one for exploration. OpenCode uses **`gentle-orchestrator`** as the base SDD conductor, and generated named profiles appear as `sdd-orchestrator-{name}` entries.

```bash
bip-ai sync --profile cheap:openrouter/qwen/qwen3-30b-a3b:free
bip-ai sync --profile-phase cheap:sdd-design:anthropic/claude-sonnet-4-20250514
```

**Full guide**: [OpenCode SDD Profiles](docs/opencode-profiles.md)

### Engram (Persistent Memory)

Your AI agent automatically remembers decisions, bugs, and context across sessions:

```bash
engram projects list          # See all projects with memory counts
engram search "auth bug"      # Find a past decision from the terminal
engram tui                    # Visual memory browser
```

**Full reference**: [Engram Commands](docs/engram.md)

---

## Documentation

| Topic                                              | Description                                                                             |
| -------------------------------------------------- | --------------------------------------------------------------------------------------- |
| [Intended Usage](docs/intended-usage.md)           | How BIP Agent is meant to be used — the mental model                                    |
| [OpenCode SDD Profiles](docs/opencode-profiles.md) | Create and manage per-phase model profiles for OpenCode                                 |
| [Engram Commands](docs/engram.md)                  | CLI commands, MCP tools, project management, team sharing                               |
| [Codebase Guide](docs/CODEBASE-GUIDE.md)           | Maintainer map for repository ownership, architecture boundaries, and review guardrails |
| [Agents](docs/agents.md)                           | Supported agents, feature matrix, config paths, and per-agent notes                     |
| [Skill Registry](docs/skill-registry.md)           | Index-first skill discovery flow, delegation contract, and usage diagrams               |
| [Pi Agent](docs/pi.md)                             | Pi package stack, commands, persona, model assignment, and troubleshooting              |
| [Components, Skills & Presets](docs/components.md) | All components, GGA behavior, skill catalog, and preset definitions                     |
| [Usage](docs/usage.md)                             | Persona modes, interactive TUI, CLI flags, and dependency management                    |
| [Backup & Rollback](docs/rollback.md)              | Backup retention, compression, dedup, pinning, and restore                              |
| [Kiro IDE](docs/kiro.md)                           | Kiro-specific setup, config paths, native subagents, and SDD behavior                   |
| [Platforms](docs/platforms.md)                     | Supported platforms, Windows notes, security verification, config paths                 |
| [Architecture & Development](docs/architecture.md) | Codebase layout, testing, and maintenance model                                         |
| [Maintenance](MAINTENANCE.md)                      | How BIP Agent syncs with its upstream source                                            |

---

## Why It Matters

- **Covers the whole cycle** (idea → reviewed code). Competitors start at the code; BIP Agent starts at the business.
- **Method, not impulse.** Guided by specs, by tests, and by adversarial review.
- **Agent-agnostic** (16 agents). No dependency on a single AI tool.
- **Adversarial quality.** A green test suite is a smoke detector; BIP Agent also sends someone to try to light a fire.
- **Persistent memory.** Context is not lost between sessions.
- **Complete traceability.** From idea to code, auditable end to end.

---

## Attribution

BIP Agent is a private, standalone white-label product derived from
[`Gentleman-Programming/gentle-ai`](https://github.com/Gentleman-Programming/gentle-ai)
under the MIT license, extended with the BIP Blueprint planning layer and a
BIP-owned method. See [MAINTENANCE.md](MAINTENANCE.md) for the upstream sync model.

---

<div align="center">
<a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
</div>
