# M3: Local ↔ cloud

## Problem Statement

The developer often starts work locally. They pick up a ticket, prototype or
spike to answer the exploratory questions, and then want the rest finished in
the background. Today there's no common way to take a ticket through its
lifecycle, no record of how far work got, and no way to hand half-finished
work to the stack.

## Solution

- An **`implement-ticket` skill** in a new `floatilla-skills` plugin. It
  takes a ticket through the lifecycle: fetch, check readiness (refine if
  needed), branch, implement with TDD, PR, then review → amend → merge in the
  stack, then close. It writes a **checkpoint comment** after each step.
- The **same skill** runs in local Claude Code sessions (through the
  project's plugin settings) and inside sandboxes (built into the image), so
  local and stack work follow identical steps.
- **`floatilla handoff FLOAT-n`**, or the skill's own handoff step:
  1. pushes the work-in-progress branch;
  2. writes a handoff checkpoint (done, remaining, decisions, open
     questions);
  3. dispatches with `resume_from: checkpoint`.

  The stack's code-worker then continues from the branch and checkpoint.

## User Stories

1. As the developer, I want to run the `implement-ticket` skill on FLOAT-n in
   my local session, so that I follow the same lifecycle as the agents.
2. As the developer, I want the skill to check readiness first and grill me
   locally if the ticket isn't ready, so that I don't start on vague work.
3. As the developer, I want a checkpoint comment on the ticket after each
   lifecycle step, so that anyone (human or agent) can see exactly where the
   work is.
4. As the developer, I want to hand off at any step with one command, so
   that the stack finishes my spike.
5. As the developer, I want the `implement-ticket` skill's handoff step to
   draft the checkpoint from my diff and session for me to edit, so that the
   agent gets accurate context. `floatilla handoff` on its own drafts from
   git only, and accepts a checkpoint the skill has already prepared.
6. As the developer, I want the stack's code-worker to continue from my
   branch and the last checkpoint, not start over, so that no exploratory
   work is lost.
7. As the developer, I want handed-off work to go through the same
   review → amend → merge loop, so that local work isn't trusted
   differently.
8. As an agent, I want the context pack in `RunInit` to include the ticket,
   checkpoints, linked PRs and summaries of earlier runs, so that I can
   resume without reading the whole history.
9. As the developer, I want handoff available from the TUI (V6) and the CLI,
   so that I can use whichever is to hand.
10. As the developer, I want the skill to use the project's glossary and
    ADRs, so that its tickets and code use our vocabulary.

## Implementation Decisions

- **`floatilla-skills` plugin repo** holds `implement-ticket` and any future
  floatilla skills. It's enabled in each repo's project settings and
  installed in the sandbox image at build time.
- **Lifecycle steps and checkpoint format:** each checkpoint is a
  structured comment (machine-readable header and readable body) with step,
  done, decisions, next, and branch@SHA. The ledger parses checkpoints into
  the work item's timeline.
- **The skill behaves differently by context:**
  - **Locally**, it grills in the session and uses the Plane MCP server.
  - **In a sandbox**, it never asks interactively. It goes through the
    refiner (waiting) path, and does Plane and GitHub writes through sidecar
    actions.
- **Dispatch payload** gains `resume_from` (checkpoint ID) and `branch`.
- **The context pack** is assembled by the ledger: ticket, checkpoints, links,
  and summaries of earlier runs.
- **Gateway addition:** `Handoff`. **CLI:** `floatilla handoff`, and the TUI
  handoff view (V6).
- **Who drafts the checkpoint:** the skill drafts it from the session (it has
  the context). The CLI drafts from git only (branch, diff, commits) and never
  calls a model itself; it accepts a skill-prepared checkpoint as input.
- **Sandbox image:** the skill is installed at a pinned version, alongside
  Matt Pocock's vendored skills.

## Testing Decisions

- **Skill tests:** scripted harness runs of the skill against a fixture
  ticket and repo, checking the checkpoint comments and branch outcomes at
  each step.
- **Handoff flow test:** local checkpoint → dispatch with resume → the
  code-worker's `RunInit` contains the checkpoint, and the run continues on
  the same branch.
- **Checkpoint parser** round-trip tests.

## Out of Scope

- Handing work from the stack back to a local session.
- Cloud hosting. "Cloud" here means the local stack, running in the
  background.

## Further Notes

- Depends on M2 (Plane write-back, refiner path).
- Amended by the ticket review (rounds 7–8): see
  `amendments-ticket-review.md`.
