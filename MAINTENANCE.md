# Maintenance — Syncing BIP Agent with upstream

BIP Agent is a **private, standalone** white-label product derived from
[`Gentleman-Programming/gentle-ai`](https://github.com/Gentleman-Programming/gentle-ai)
under the MIT license. It is **not** a GitHub fork, so the GitHub "Sync fork"
button does not apply — upstream changes are integrated manually via git
remotes. This document is the source of truth for that process.

## Remote topology

```
bip       git@github.com:toniJC/bip-agent.git            # the private product (push here)
upstream  https://github.com/Gentleman-Programming/gentle-ai.git   # the source (read-only)
origin    https://github.com/toniJC/gentle-ai.git        # legacy public fork (vestigial)
```

Verify with `git remote -v`. Only `bip` and `upstream` matter for maintenance.

## Sync workflow

Run this when upstream ships changes worth adopting:

```bash
git fetch upstream                    # pull Gentleman's new commits
git checkout main
git merge upstream/main               # integrate; resolve conflicts (see below)
go test ./...                         # safety net — everything must be green
git push bip main                     # publish to the private product repo
```

For a workspace-isolated trial before merging into `main`, do it on a branch:

```bash
git fetch upstream
git switch -c sync/upstream-$(date +%Y%m%d)
git merge upstream/main
go test ./...
# review, then fast-forward main once satisfied
```

## Use merge, not rebase

- The one-time jump to upstream v2.1.0 was a **rebase** to reset the base. That
  is a deliberate, occasional operation — it rewrites history.
- **Recurring** upstream syncs must use **merge**. Merge is repeatable: each sync
  is a single merge commit with conflicts resolved once, and it never rewrites or
  force-pushes published history. Rebasing on every sync forces re-resolving the
  same conflicts and force-pushing — do not do it.

## Why conflicts stay small (the isolation discipline)

Every merge is cheap **only because** BIP-specific work is isolated. Preserve
this on all future changes:

- **Brand goes through the chokepoint.** All naming/phrases route through
  `internal/brand/` (`brand.go`, `pack.go`, `phrases.go`). Upstream never edits
  these, so brand conflicts concentrate in one predictable place instead of being
  scattered across the tree.
- **Features live in their own files.** BIP-only code (the 14 `bip-plan-*`
  skills under `internal/assets/skills/`, `internal/components/bipplan/`, the
  BIP Blueprint wiring) lives in files upstream does not touch, so it does not
  conflict. New BIP features must follow the same rule: new files/packages and
  **additive** entries (dedicated const blocks with sentinel comments in
  `internal/model/types.go`), never edits interleaved into upstream-owned logic.

The rule of thumb: a line of ours **inside** a file upstream also edits is a
guaranteed future conflict; a line of ours in a file only we own never conflicts.

## Safety nets after a sync

After resolving a merge, these catch regressions before you push:

- `go test ./...` — the full suite must be green. Notable guards:
  - **Brand golden-rule test** (`internal/brand/…`) — fails if branding regressed.
  - **Trademark audit** (`internal/assets/bipplan_trademark_test.go`) — asserts no
    `bmad`/`bmm` strings leak into shipped skills.
  - **Component invariants** (`internal/planner/mvp_invariants_test.go`,
    `internal/components/uninstall/mvp_invariants_test.go`) — assert every catalog
    component is installable and uninstallable. These exist because a missing
    registration once shipped a broken component past a green suite.
- **Smoke test the binary** for anything non-trivial:
  ```bash
  go build -o /tmp/bip-ai ./cmd/gentle-ai
  HOME=/tmp/biptest /tmp/bip-ai install --components bip-plan --agents claude-code --scope global
  ```

## Cadence

- Do **not** sync every upstream commit. Sync **per upstream release** or on a
  monthly rhythm — let upstream changes stabilize first.
- **Small syncs** (bugfixes, minor features): a direct `merge` + green suite is
  enough.
- **Large syncs** (major version jumps like v2.1.0): treat as an SDD change —
  explore → plan → apply → judgment-day — the same way the v2.1.0 upgrade was
  handled. Big merges hide install/uninstall breakage that only adversarial
  review on the real diff catches.

## Not to be confused with `bip-ai sync`

The `bip-ai sync` **command** updates a user's already-installed agent configs to
the current binary version on their machine. It has nothing to do with syncing
this repository against upstream. This document is about the latter.
