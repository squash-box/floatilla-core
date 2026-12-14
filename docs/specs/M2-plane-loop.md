# M2: Plane loop

## Problem Statement

Tickets that aren't fully specified waste agent runs and produce the wrong
code. The developer wants every dispatched ticket checked against a
definition of ready. Unready tickets should be fleshed out by grilling the
developer, asynchronously, through the ticket's own comments. The developer
also needs to see what is waiting on them and what is stuck, and to steer any
PR into any lifecycle stage from the terminal.

## Solution

- **`source-plane`:** polls Plane for comment and issue changes, and carries
  out write-back (state transitions, comments, sub-issues).
- **Rules:** dispatch → `story-readiness`. If not ready → `refiner`. The
  refiner posts a **round of numbered questions with recommended answers** as
  one Plane comment, ends as `waiting`, and the ticket moves to **Needs you**.
  A reply comment from the developer resumes the refiner. When the ticket is
  ready, it moves on to the code-worker.
- **Floatilla writes Plane states:** dispatched → In Progress; waiting →
  Needs you; PR opened → In review; merged → Done.
- **Stalled detection:** per-state time limits, published as
  `workitem.stalled`.
- **TUI:** a Needs-you inbox (answer in place) and PR stage control.

## User Stories

1. As the developer, I want every dispatched ticket checked against the
   definition of ready, so that agents only start on well-specified work.
2. As the developer, I want unready tickets handed to a refiner that grills
   me through Plane comments, so that tickets get fleshed out without me
   having to start a session.
3. As the developer, I want each grilling round as one comment, with numbered
   questions and recommended answers, so that I can reply "yes" or "all yes
   except 3: …".
4. As the developer, I want the ticket moved to Needs you while it waits for
   me, so that Plane shows what's blocked on me.
5. As the developer, I want my reply comment to resume the refiner with the
   whole thread, so that the conversation continues where it stopped.
6. As the developer, I want the refiner to split an oversized ticket into
   sub-issues with blocked-by relations, so that each piece fits in one PR.
7. As the developer, I want a refined ticket to continue to the code-worker
   automatically, so that the flow doesn't need re-dispatching.
8. As the developer, I want floatilla to keep Plane states in sync (In
   Progress, Needs you, In review, Done), so that Plane reflects reality.
9. As the developer, I want a Needs-you inbox in the TUI where I can accept
   recommendations one by one or override them, so that I never have to leave
   the terminal.
10. As the developer, I want answers from the TUI posted as ordinary Plane
    comments, so that the ticket holds the whole conversation.
11. As the developer, I want stalled items detected by per-state time limits
    (agent without a heartbeat, Needs you too long, In review too long, cycle
    cap reached) and highlighted in the work list, so that stuck work stands
    out.
12. As the developer, I want stall events that rules can act on (retry,
    re-dispatch), so that common stalls fix themselves.
13. As the developer, I want to adopt an existing PR into the flow at any
    stage, so that human-written PRs can use the agent pipeline.
14. As the developer, I want to promote a draft to ready, request a
    re-review, send findings plus my own notes to the amender, enqueue a
    merge, hold or unhold, close, or revert a PR from the TUI, so that I can
    steer any PR when I choose to.
15. As the developer, I want every manual PR action recorded as an event with
    `actor: human` and tagged as an intervention, so that interventions feed
    into calibration.
16. As the developer, I want a work item detail view with a timeline, runs,
    transcripts and the review panel, so that I can understand any item fully.

## Implementation Decisions

- **`source-plane`:**
  - polls the Plane API with cursors (target ~5 s, within rate limits);
  - owns the FLOAT project;
  - actions: `transition`, `comment`, `create_subissue`, `link`;
  - the linker writes subject → correlation links (from branch and PR
    conventions, and Plane links).
- **Plane states** (already set up): Backlog, Todo, In Progress, Needs you,
  In review, Done, Cancelled. "Ready for agent" and "Agent working" have been
  deleted.
- **Definition of ready:**
  - problem statement;
  - testable acceptance criteria;
  - target repo;
  - one-PR scope;
  - no unanswered questions;
  - no unresolved blockers.

  The criteria live in `floatilla-rubrics`. Until M4 wires that repo in,
  they're provided as mounted config. The definition of ready is **passed to
  readiness and refiner runs in `RunInit`**, because applying it is their job.
  How those agents are **scored** stays hidden: rubrics plus outcome labels
  (first-time merge, bounce-backs, reverts), per the ADR-0010 amendment.
- **Refiner:** uses the grilling and to-tickets skills (Matt Pocock's,
  pinned and vendored in the image). Its result is either `waiting` with a
  **typed question round** (each question with its recommended answer, plus
  the round's comment ID) or `refined`. The Plane comment is rendered from the
  typed round, and the Needs-you inbox reads the typed round rather than
  parsing comment text. The run ends after posting, and no container waits
  for the answer.
- **Rules added in M2:**
  - dispatch → readiness;
  - not ready → refiner;
  - Plane comment by a human on a waiting item → refiner;
  - refined or ready → code-worker;
  - state write-backs;
  - stalled → retry once, then flag.
- **Stalled detector:** in the ledger, with per-state limits from config.
- **Gateway additions:** `AnswerPrompt` (posts a comment), `PrAction`, and
  `GetWorkItem` with timeline and transcripts.
- **TUI:** Needs-you inbox (V2), work item detail (V4), PR stage control (V5).

## Testing Decisions

- **Fake Plane source** replaying fixtures. Flow test: dispatch an unready
  ticket → refiner round → reply comment → refined → code-worker starts.
- **State write-back test:** every transition produces exactly one Plane
  action, and redelivery doesn't duplicate comments.
- **Stalled detector tests** with a fake clock, one per state.
- **PR action tests:** each action produces the right events and actions;
  actions that aren't allowed are refused with a reason.
- **TUI:** snapshot tests of the views at 80×24 and 120×40, plus key-flow
  tests for answering and the PR menu.

## Out of Scope

- The automatic dispatcher.
- Webhooks.
- Rubric scoring of readiness (M4).

## Further Notes

- Depends on M1.
- Amended by the ticket review (rounds 7–8): see
  `amendments-ticket-review.md`.
- The refiner's question format is the same one used in the grilling
  sessions, so it follows the grilling skill's conventions.
