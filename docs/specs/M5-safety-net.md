# M5: Safety net

## Problem Statement

Autonomous merging, with no human approval, is only acceptable if mistakes
are caught and undone quickly, and if the developer can stop everything
instantly. Merge-queue checks catch most problems before a merge, but not all
of them.

## Solution

- **merge-watch:** after every autonomous merge, a rule watches main's CI for
  a set window. On a regression, `floatilla-merger` opens a revert PR. It must
  pass the required checks, then it's merged. The ticket is reopened with the
  failure attached, and the revert becomes an outcome label for calibration.
- **Kill switches and fuses** in KV `control`, checked by daemons before
  every dispatch and by sources before every action:
  - global pause;
  - per-repo merge `auto`/`off`;
  - per-repo maximum merges per hour;
  - per-agent-kind pause;
  - an automatic revert-rate fuse that switches a repo's merging off.
- **TUI:** the kill switch view (V8), plus toasts for trips and reverts.

## User Stories

1. As the developer, I want main's CI watched after every autonomous merge,
   so that regressions are detected right away.
2. As the developer, I want a regression to trigger an automatic revert PR
   that is merged once checks pass, so that main recovers without me.
3. As the developer, I want the reverted ticket reopened with the failure
   attached, so that the work gets redone with the new information.
4. As the developer, I want a global pause that stops all new runs and
   actions immediately, so that I can halt everything.
5. As the developer, I want merging switched on or off per repo, so that I
   can keep a repo at "approved, not merged" when I want to.
6. As the developer, I want a maximum number of merges per hour per repo, so
   that a burst of bad merges is capped.
7. As the developer, I want to pause an individual agent kind, so that I can
   stop one misbehaving agent and leave the others running.
8. As the developer, I want an automatic fuse that switches a repo's merging
   off when its revert rate passes a threshold, so that the system protects
   itself.
9. As the developer, I want every switch change and fuse trip recorded as an
   event and shown as a toast, so that I always know why automation stopped.
10. As the developer, I want reverts recorded as outcome labels on the
    original runs, so that the reviewer and code-worker scores reflect real
    failures.

## Implementation Decisions

- **merge-watch rule:**
  - triggered on `merged`;
  - watches check suites on the merge commit and on main for a configurable
    window;
  - `do: github.revert`, which creates the revert PR as `floatilla-merger`
    and enqueues it;
  - then `plane.transition` (reopen) plus a comment.
- **Control is read at the point of action:** sources and daemons read KV
  `control` every time, never from a cache that could be stale.
- **The fuse** is evaluated by the ledger: it computes the revert rate over
  the last N merges per repo and writes the switch.
- **Gateway additions:** `GetControl` and `SetControl`. **TUI:** V8.

## Testing Decisions

- **merge-watch flow test:** fake GitHub with a failing check on main after a
  merge → revert PR → merged → ticket reopened.
- **Kill switch tests:** with each switch set, check that the daemon refuses
  dispatch and sources refuse actions. Every path is covered.
- **Fuse test:** synthetic revert history crosses the threshold → the switch
  trips → an event is emitted.

## Out of Scope

- Deploy and error-rate health signals.
- Risk tiers.

## Further Notes

- Depends on M1 (merging) and M2 (Plane write-back).
- Could be brought forward if autonomous merging feels risky before M4.
