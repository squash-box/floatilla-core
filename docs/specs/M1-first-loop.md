# M1: First loop

## Problem Statement

The developer wants a ticket dispatched from the terminal to end up as a
merged PR. On the way it should be reviewed by an independent agent and
amended in as few revisions as possible, with no human gates, and with every
step traced, costed and versioned from the start.

## Solution

A local stack that runs the core loop end to end:

```
floatilla dispatch FLOAT-n (TUI/CLI)
  → gateway → src.cli.dispatch
  → daemon rule → RunRequest(code-worker)
  → launcher: sandbox + sidecar → runner (Claude Agent SDK, bypass mode)
  → branch, then actions.github.open_pull_request (as floatilla-coder)
  → source-github (polling) → check_suite.completed on the PR head
  → if CI red: re-run failed jobs once → still red: ci-fixer run → new commit → CI again (attempt cap)
  → if CI green: reviewer run (fresh context)
  → structured review: all findings in one pass
  → if changes requested: amender run → new commit → CI → reviewer again (cycle cap)
  → if approved: actions.github.enqueue_merge(expected_head_sha)
  → merge queue → merged
```

Every new commit goes through the same gate: push → CI → (ci-fixer if red) →
reviewer, only on green. The reviewer never reviews a red build (ADR-0013).

The TUI shows the **work list** and the **live event flow**. The ledger
records every work item and run, and every run produces a **manifest**, a
**transcript** and an OpenTelemetry trace.

## User Stories

1. As the developer, I want to run `floatilla dispatch FLOAT-n` (or dispatch
   from the TUI), so that a ticket starts being worked on.
2. As the developer, I want the code-worker to create a branch
   `FLOAT-n/<slug>` and a PR titled `[FLOAT-n]`, so that work is linked to its
   ticket.
3. As the developer, I want every PR reviewed by a reviewer agent with no
   access to the coder's transcript, so that the review is a fresh pair of
   eyes.
4. As the developer, I want the reviewer to report every finding it can in
   one pass, including pattern findings that cover every occurrence, so that
   the amender can fix everything in as few revisions as possible.
5. As the developer, I want the reviewer never to push code, so that every
   change is reviewed by an agent that didn't write it.
6. As the developer, I want an amender agent that applies a batch of findings
   and pushes one revision, so that review cycles converge quickly.
7. As the developer, I want a configurable cap on review cycles, so that a
   loop that isn't converging stops and is flagged.
8. As the developer, I want approved PRs merged through the merge queue,
   pinned to the approved head commit, so that nothing unreviewed is merged.
9. As the developer, I want `source-github` to poll as quickly as possible
   using conditional requests, so that the loop reacts within seconds and
   without webhooks.
10. As the developer, I want sandboxes to hold no secrets, with the sidecar
    injecting credentials into outbound requests, so that a prompt injection
    or a leaked transcript exposes nothing.
11. As the developer, I want runs to use my Claude subscription token, with a
    concurrency cap of 4, so that local use costs no API spend.
12. As the developer, I want each run's cost recorded (marked as estimated on
    a subscription), so that cost is tracked from day one.
13. As the developer, I want a work list in the TUI showing each item's
    stage, status, active agent, PR, cycle count and cost, so that I can see
    what's happening.
14. As the developer, I want a live event flow in the TUI, so that I can watch
    the system work.
15. As the developer, I want every run to produce a manifest (agent version,
    model, rule version, image digest, repo SHA, cost) and a full transcript,
    so that runs can be reproduced and scored later.
16. As the developer, I want one trace per work item, across sources,
    daemon, runs and actions, so that I can follow a story end to end in
    Grafana.
17. As the developer, I want duplicate events and redeliveries never to start
    duplicate runs, so that the loop is idempotent.
18. As the developer, I want a runaway chain stopped by hop limits and a cost
    budget per work item, so that loops can't spend without limit.
19. As the developer, I want runs that die or hang to be reported as
    `failed (lost/timeout)` by a watchdog, so that chains never stall
    silently.
20. As the developer, I want agent definitions in YAML files that hold the
    harness, model, prompt, skills, result schema, allow-lists, budget,
    timeout and cycle cap, so that agents are configured, not coded.
21. As the developer, I want the code-worker and amender to work with TDD, so
    that PRs carry tests for their acceptance criteria.
22. As the developer, I want the reviewer to run only once CI is green on the
    PR's head commit, so that reviews focus on design and correctness rather
    than broken builds.
23. As the developer, I want a ci-fixer agent that repairs a red build on a
    floatilla PR (after one automatic re-run of the failing jobs to rule out
    flaky tests), so that CI failures don't stall the loop.
24. As the developer, I want the ci-fixer limited by a configurable attempt
    cap (default 3), after which the item is marked stalled, so that a build
    it can't fix doesn't loop forever.
25. As the developer, I want every run's tool input and output recorded from
    M1 onwards, so that every run can later become a replayable backtest
    episode.
26. As the developer, I want the nightly smoke test triggered by a scheduled
    GitHub Actions workflow without any secret leaving my machine, so that
    the live loop is checked every night.

## Implementation Decisions

**Core (Go):**
- **`source-github`:**
  - polling with ETag / `If-None-Match` (target ~5 s, adaptive to rate
    limits);
  - deterministic event IDs;
  - ownership list of repos;
  - an allow-list of actions per agent kind;
  - actions: `comment`, `review` (on behalf of the reviewer app),
    `open_pull_request` and update PR, `rerun_failed_jobs`, `enqueue_merge`,
    `mint_token` (for the sidecar only, delivered by request/reply on the
    sidecar's run-scoped inbox, never through a stream);
  - **smoke trigger:** a `workflow_dispatch` or `repository_dispatch` event in
    the throwaway repo becomes `smoke.requested` only when the actor is
    `github-actions[bot]` and the repo and workflow match the configured
    smoke workflow;
  - token buckets per installation.
- **Daemon:**
  - YAML rules with conditions in CEL, type-checked when they load;
  - idempotency keys with states (claimed → dispatched → done) and an epoch;
  - hop limits and per-correlation limits, including the review cycle cap;
  - a lease per subject;
  - publishes `RunRequest` to RUNS and actions to ACTIONS;
  - resolves `agent_version` (the floatilla-agents commit of the definition)
    when it dispatches, and records it in the `RunRequest`;
  - rules versioned by commit.
- **Launcher:**
  - consumes RUNS with a concurrency cap (default 4);
  - a runtime interface, with plain Docker as the default;
  - starts the sidecar and the sandbox as a pair on an isolated network
    where the sidecar is the only way out;
  - mounts the agent definition at the pinned `agent_version` commit;
  - the watchdog publishes `failed{lost|timeout}`.
- **Ledger:** Postgres projection of work items, runs, events and manifests;
  per-correlation cost; the context-pack query.
- **Gateway:** Connect API with `Dispatch`, `ListWorkItems`, `GetWorkItem`,
  `WatchEvents`, `StopRun`, `GetStackStatus` (health, concurrency in use and
  the cap, pause flag, subscription usage estimate) and `SearchTickets` (Plane
  search for the dispatch dialog).

**Agents:**
- **Sidecar (Go):**
  - bridges the bus with run-scoped NATS credentials;
  - egress proxy with an allow-list per agent definition;
  - injects credentials: model API or subscription OAuth token;
  - serves git through a **reverse proxy** that adds the installation token
    on the way out, so no git token ever enters the sandbox;
  - heartbeats into KV `runs`;
  - **records tool input and output** (external requests and responses) for
    every run, for replay in M4;
  - uploads transcripts to object storage;
  - redacts secrets.
- **Runner (TypeScript):**
  - harness adapter interface, with the Claude Agent SDK adapter
    (`bypassPermissions`) and a scripted adapter for tests;
  - normalises transcripts into one format (the transcript entry schema is
    part of the contract, because the TUI renders it);
  - writes the typed result;
  - writes the run manifest.
- **Agent definitions**, each with a result schema and allow-lists (Matt
  Pocock's skills are pinned and vendored into the sandbox image):
  - `code-worker`;
  - `ci-fixer`: gets the failure logs, the diff and the ticket; pushes a fix;
    result `fixed` or `gave_up` with a diagnosis;
  - `reviewer`: fresh context, gets the story plus the diff plus green CI
    results only;
  - `amender`: gets the structured findings plus the PR.

**CLI (Go, Bubble Tea):**
- `floatilla dispatch`;
- TUI frame (V0), work list (V1) and live event flow (V3). Only the frame
  waits for the Claude Design package; commands and data plumbing proceed
  from the TUI design brief.

**Rules shipped in M1:**
- dispatch → code-worker;
- CI completed **red** on a floatilla PR head → re-run failed jobs once, then
  ci-fixer (up to its attempt cap), then flag the item as stalled;
- CI completed **green** on a floatilla PR head → reviewer;
- changes requested → amender (up to the cycle cap);
- approved by the reviewer app → enqueue merge;
- cap reached → item flagged;
- `smoke.requested` → smoke dispatch against the throwaway repo.

## Testing Decisions

- **The main seam is the bus.** Every component is tested through the events
  it consumes and produces, against embedded NATS, never through its
  internals.
- **End-to-end flow test in CI:** a fake GitHub source replays fixtures, and
  the scripted harness produces deterministic results. It asserts the event
  sequence from dispatch to merge, including one red-CI → ci-fixer cycle,
  one amend cycle, cap enforcement, and duplicate suppression. It also
  asserts that the reviewer never starts on a red head commit.
- **Sidecar tests:** an egress request outside the allow-list is refused;
  injected credentials (including the git token) never appear in the sandbox
  environment or files; redaction works; every external request and response
  is recorded.
- **Watchdog test:** killing a sandbox produces `failed{lost}`.
- **Nightly live smoke test** against a throwaway repo, using the real Claude
  subscription on the developer's machine. A scheduled GitHub Actions workflow
  in that repo fires a dispatch event, which `source-github` turns into
  `smoke.requested`. Once the stack is in the cloud, the workflow calls the
  gateway's `Dispatch` with an API key instead.

## Out of Scope

- Plane integration (M2).
- Readiness and refiner (M2).
- Handoff (M3).
- Scoring (M4).
- Auto-revert (M5).
- Webhooks.
- Cloud.
- Replay mode (M4); only recording ships in M1.

## Further Notes

- Depends on M0 (contract, compose, apps, merge queue).
- Amended by the ticket review (rounds 7–8): ADR-0013, and
  `amendments-ticket-review.md`.
- The first dogfood target is the floatilla repos themselves.
