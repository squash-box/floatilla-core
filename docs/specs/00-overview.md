# Floatilla v2: overview

## Problem Statement

The floatilla POC showed that autonomous coding agents can push code and open
PRs, but it was built around a central task state machine and agents started
by hand. Four things were bolted on afterwards: cost reporting, permission
prompts that needed a "yolo" bypass, a parking model for waiting, and
manual-only starts. There was no way to measure whether the agents were any
good, or whether a change to a prompt or workflow made them better or worse.
The developer needs a dependable factory: it should take a Plane ticket from
dispatch to a merged PR with no human gates, while measuring the quality of
everything it does.

## Solution

An event-driven factory:

- **Sources** (GitHub and Plane containers) turn external changes into typed
  **events** on a NATS JetStream bus, and carry out write-back **actions**.
- **Daemons** apply versioned **rules** to events, and either dispatch
  **runs** or request actions.
- A **launcher** starts one-shot **sandboxes**. In each one, a TypeScript
  **runner** drives the Claude Agent SDK, while a **sidecar** outside the
  sandbox bridges the bus, enforces egress and injects credentials. The
  sandbox holds no secrets.
- Agents (readiness, refiner, code-worker, ci-fixer, reviewer, amender) publish typed
  results that trigger the next rule.
- The reviewer never amends. The amender applies batches of findings. Merging
  is autonomous through the merge queue, and merge-watch auto-reverts
  regressions.
- A **ledger** projects every event into **work items**, runs and scores.
- A terminal-only **TUI/CLI** dispatches work, answers questions, steers PRs,
  shows stalled items and quality trends, and holds the kill switches.
- Every change to a prompt, rule or workflow is backtested against a
  **definition of good** that agents cannot access. Divergence is measured
  every X runs or every N days.

v1 runs **locally** in Docker Compose, using the developer's **Claude
subscription**.

## Milestones

| Milestone | Spec issue | Outcome |
| --- | --- | --- |
| M0 Foundations | M0 spec | Repos, contract, local stack, GitHub Apps |
| M1 First loop | M1 spec | Dispatch → code-worker → PR → green CI (ci-fixer if red) → reviewer → amender → autonomous merge, visible in the TUI, fully traced |
| M2 Plane loop | M2 spec | Readiness check, refiner grilling over Plane comments, Needs-you inbox, stalled detection, PR stage control |
| M3 Local ↔ cloud | M3 spec | `implement-ticket` skill, checkpoints, handoff from a local session to the stack |
| M4 Quality | M4 spec | Archive, scoring, rubrics repo, rules replay, agent replay, divergence, scores view |
| M5 Safety net | M5 spec | Merge-watch with auto-revert, kill-switch fuses |

## Repos

| Repo | Desk | Owns |
| --- | --- | --- |
| `floatilla-core` | core | Contract (protobuf), sources, daemon, launcher, ledger, gateway, archiver, compose |
| `floatilla-agents` | agents | Sidecar (Go), runner (TS), harness adapters, agent definitions, lab (backtest runner, scorers, calibrator) |
| `floatilla-cli` | cli | `floatilla` CLI and TUI (Go, Bubble Tea) |
| `floatilla-skills` | agents | Floatilla's Claude Code skills plugin (`implement-ticket`, …), used locally and in sandboxes |
| `floatilla-rubrics` | human only | Definition of good (never provisioned to any agent) and definition of ready (given to readiness and refiner runs; their scoring stays hidden) |

## Principles

1. Everything that happens is an event, with a trace, a cost and a version.
2. Provisioning is the security boundary. Agents run in bypass mode inside a
   sandbox that holds no secrets.
3. No human gates on code. The only human-gated artefact is the definition of
   good.
4. Agents run once and end. Waiting is the end of a run, never a container
   sitting idle.
5. Local first, cloud ready: the same images and config shape in both.
6. Measure everything: changes to prompts and workflows are backtested before
   they merge.

## Out of Scope (v1)

- Cloud hosting, auth and multiple users.
- The automatic dispatcher.
- OpenAI and Codex harnesses.
- Shadow mode.
- Risk tiers.
- Teams and WhatsApp sources.
- Merge-watch health signals beyond main CI.

## Further Notes

- Decisions are recorded in `floatilla-core/docs/adr/`, and terms in
  `floatilla-core/GLOSSARY.md`.
- The full grilling record is `floatilla-core/docs/v2-grill-log.md`. The
  architecture reference is `floatilla-core/docs/architecture-v2.md`; where it
  conflicts with the ADRs, the ADRs win.
- The TUI design brief is `floatilla-cli/docs/tui-design-brief.md`.
- The ticket review (rounds 7–8) amended the specs; see
  `floatilla-core/docs/specs/amendments-ticket-review.md`.
