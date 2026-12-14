# M4: Quality

## Problem Statement

Without measurement, a change to a prompt, rule or workflow is a guess. The
developer needs:

- a **definition of good** that agents can't touch;
- scores for every agent kind against it;
- periodic measurement of **divergence**, every X runs or every N days;
- a backtest of every change to a prompt, rule or workflow before it merges.

## Solution

- **`archiver`:** copies all streams and transcripts to long-term storage.
  Locally this is MinIO or a mounted volume, as Parquet/JSONL.
- **`floatilla-rubrics`:** a human-only repo holding the definition of good
  (a rubric per agent kind, including ci-fixer, with the judge model pinned)
  and the definition of ready. Core mounts it as read-only config. No agent
  is ever given access to the repo. The definition of ready reaches readiness
  and refiner runs only as text in `RunInit`; the rubrics that score them
  never do (ADR-0010 amendment).
- **Episode builder:** turns archived work items into episodes (input event,
  repo SHA, recorded tool input and output, outcome).
- **Two kinds of backtest:**
  - **Rules replay** (deterministic): archived events run through candidate
    rules, and the decisions are compared.
  - **Agent replay:** candidate agent versions re-run in `lab` (actions
    recorded, never executed). Results are scored by deterministic checks plus
    an LLM judge against the rubric, with N samples per episode.
- **Divergence measurement**, per agent kind, at whichever comes first: every
  X runs or every N days. It compares against the baseline and emits
  `divergence.detected`.
- **Labeller:** later events (reverts, PRs closed unmerged, tickets bounced
  back, human interventions) are attached to past runs as outcome labels for
  calibration.
- **TUI:** the scores and divergence view (V7).

## User Stories

1. As the developer, I want the definition of good in a repo no agent can
   read or write, so that agents can't game or change how they're scored.
2. As the developer, I want each rubric versioned with its judge model
   pinned, so that a score always says which rubric and judge produced it.
3. As the developer, I want every run, event and transcript archived, so that
   any past run can be scored or replayed.
4. As the developer, I want episodes built automatically from completed work
   items, so that backtest suites grow from real work.
5. As the developer, I want curated golden suites per agent kind, so that key
   cases are always covered.
6. As the developer, I want every PR that changes a prompt, agent definition,
   rule or workflow to run the relevant backtest and post the result as a
   check, so that regressions are blocked before they merge.
7. As the developer, I want rule changes replayed deterministically against
   past events, with the changed decisions listed, so that workflow changes
   are cheap to evaluate.
8. As the developer, I want candidate agent versions replayed in an isolated
   lab, where actions are recorded and never executed, so that backtests
   can't touch real repos or tickets.
9. As the developer, I want several samples per episode, with pass rate and
   spread reported, so that model randomness doesn't mislead me.
10. As the developer, I want divergence measured per agent kind every X runs
    or N days, whichever comes first, so that drift is caught even when
    nothing has changed.
11. As the developer, I want a divergence event that rules can act on (for
    example pausing auto-merge for that agent kind), so that drift has
    consequences.
12. As the developer, I want outcome labels attached automatically from later
    events (reverts, rejected PRs, tickets bounced back, my interventions),
    so that I can check whether the definition of good still predicts real
    outcomes.
13. As the developer, I want a scores view with trends, baselines, backtest
    reports and the regressed episodes linked to their transcripts, so that I
    can see the quality of the factory at a glance.
14. As the developer, I want the amender scored on findings resolved per
    revision and revisions needed to reach approval, so that "as few
    revisions as possible" is measured.
15. As the developer, I want the reviewer scored on findings that later
    turned out to be real (from reverts and later fixes), so that review
    quality is grounded in outcomes.

## Implementation Decisions

- **Lab isolation:**
  - `env=lab` events go under `lab.`;
  - no source consumes `lab.actions`;
  - a recorder stores lab actions;
  - sources refuse any action whose `env` isn't prod.
- **Replay from recorded tool input and output:** recording ships in M1, so
  every run since M1 is a candidate episode. M4 adds replay mode: the sidecar
  serves recorded responses. When a request
  hasn't been recorded, the run fails and the episode is marked "not
  replayable". Repos are rebuilt from their commit SHA.
- **Backtest runner and calibrator** are agents-desk **lab services**, not
  sandboxed agent runs. They're triggered by `src.schedule.tick` and by
  run-count triggers, and publish `lab.backtest.completed` and
  `divergence.detected`.
- **Backtest gate:** GitHub Actions can't reach the local stack, so the stack
  runs the gate itself. When a PR changes an agent definition, prompt, skill
  or rule, the stack runs the relevant backtest and posts the result to the
  PR through a `github.create_check_run` action (pass or regress against
  configured tolerances). The ruleset requires that check.
- **Ledger additions:** episodes, scores, labels, measurements.
- **Gateway additions:** `GetScores`, `ListBacktests`, `GetBacktest`.
- **`source-schedule`:** cron-driven ticks.

## Testing Decisions

- **Rules replay** is tested with a fixed event archive and two rule
  versions, checking exactly which decisions differ.
- **Agent replay** is tested with the scripted harness and a fixture episode.
  It checks that lab actions are recorded and never reach sources.
- **Scorers:** includes the ci-fixer's "green without weakening tests"
  check (no skipped, deleted or loosened tests). Deterministic checks are
  unit-tested on fixtures. The LLM judge
  is tested for parsing and determinism of the score's shape, not for its
  verdicts.
- **Divergence trigger** is tested with a fake clock and run counter: it fires
  at X runs or N days, whichever comes first.

## Out of Scope

- Shadow mode on live traffic.
- Editing rubrics from any floatilla interface.
- Cloud storage. Local object storage is enough for v1.
- A screen for labelling runs by hand. Outcome labels come only from later
  events.

## Further Notes

- Depends on M1 (manifests, transcripts) and M2 (interventions as events).
- Capturing manifests, transcripts and tool input and output from M1 onwards
  is what makes this milestone possible.
- Amended by the ticket review (rounds 7–8): see
  `amendments-ticket-review.md`.
