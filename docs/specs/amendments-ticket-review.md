# Spec amendments from the ticket review (rounds 7–8, 2026-12-13)

These amend FLOAT-25…30. Where they conflict with the spec text, they win.
ADRs: 0010 (amended) and 0013 (new).

## Process and setup

1. **Two `ready-for-human` setup tickets replace all the per-desk ones**
   (CORE-07, CORE-25, AGENTS-01, AGENTS-22, CLI-02). They're owned by core:
   - **Account setup (M0):**
     - create `floatilla-agents`, `floatilla-cli`, `floatilla-skills` and
       `floatilla-rubrics`;
     - create the 3 GitHub Apps and install them;
     - configure rulesets and the merge queue on all 5 repos;
     - run the spike on whether a GitHub App's approval counts toward the
       required reviews.
   - **Smoke repo (M1):** the throwaway repo, its scheduled smoke workflow,
     and the subscription secret on the developer's machine.
2. **Granularity stays as proposed.** CORE-02 remains one contract ticket.
3. **TUI design gate:** only the TUI frame (CLI-07, V0) is blocked by the
   design package (CLI-03). Everything else proceeds.
4. **No labelling screen in v1.**

## Contract and core

5. **The reviewer waits for green CI.** Its rule triggers on
   `check_suite.completed` (success) for the PR's head commit, not on PR
   opened or synchronized. Every new commit, including the amender's, goes
   push → CI → (ci-fixer if red) → reviewer.
6. **New agent kind, `ci-fixer` (M1):**
   - **Trigger:** CI fails on a PR that floatilla wrote or adopted. First,
     the failing jobs are re-run once (a `github.rerun_failed_jobs` action)
     to rule out flaky tests.
   - **Input:** failure logs, the diff and the ticket.
   - **Output:** it pushes a fix.
   - **Limit:** a configurable attempt cap (default 3), after which the item
     is marked stalled.
   - **Typed result:** `fixed` or `gave_up`, with a diagnosis.
   - **Scoring:** it has its own hidden definition of good: CI goes green
     without weakening tests.
7. **New actions:**
   - `github.open_pull_request` and update PR (PRs are opened through an
     action, not a raw API path);
   - `github.rerun_failed_jobs`;
   - `github.create_check_run`, used to post backtest results as PR checks
     from the local stack.
8. **New gateway calls:**
   - `GetStackStatus`: health, concurrency in use and the cap, pause flag,
     subscription usage estimate. Needed for the TUI header in M1.
   - `SearchTickets`: Plane search for the dispatch dialog (M1).
9. **Typed refiner rounds.** The refiner's `waiting` result carries the
   structured round (questions, each with its recommended answer). Plane
   comments are rendered from it, and the Needs-you inbox reads the
   structured data.
10. **The definition of ready is visible, its scoring is not** (ADR-0010
    amendment). `RunInit` carries the definition of ready for readiness and
    refiner runs. The rubrics that score them stay hidden.
11. **Smoke test trigger.** A scheduled GitHub Actions workflow in the
    throwaway repo fires a dispatch event. `source-github` checks that it
    came from that workflow (actor `github-actions[bot]`, repo, workflow)
    and emits `smoke.requested`, which a rule dispatches. No secret leaves
    the laptop. In the cloud, the workflow will call the gateway's
    `Dispatch` with an API key instead.
12. **The transcript entry schema goes in the contract** (the TUI renders
    it). The sidecar ↔ runner protocol stays internal to the agents desk.
13. **Agent definitions** are mounted by the launcher from floatilla-agents
    at a pinned commit, and the **daemon resolves `agent_version` when it
    dispatches**.
14. **Token delivery:** `mint_token` reaches the sidecar by request/reply on
    its run-scoped inbox, never through a stream.
15. **Generated code** is published to GitHub Packages (npm) plus git tags
    (Go module, buf input). No Buf Schema Registry.

## Agents

16. **Git goes through a reverse proxy in the sidecar**, not a credential
    helper. No git token ever enters the sandbox.
17. **Recording tool input and output moves to M1** (AGENTS-33), so every
    run from M1 onwards can become a replayable episode. Replay mode stays in
    M4.
18. **The backtest runner is a lab service**, not a sandboxed agent run.
19. **Matt Pocock's skills are pinned and vendored** into the sandbox image.
20. **Handoff drafts:** the `implement-ticket` skill drafts the checkpoint
    from the session. The `floatilla handoff` CLI drafts from git only, and
    accepts a checkpoint the skill has already prepared.
