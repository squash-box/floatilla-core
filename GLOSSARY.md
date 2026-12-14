# Floatilla

An event-driven factory that takes work items from dispatch to merged code
using autonomous agents, and measures the quality of everything it does.

## Work

**Work item**:
A Plane ticket that floatilla tracks, together with all the events, runs and
PRs linked to it by correlation.
_Avoid_: task, job, story (when you mean the tracked whole)

**Dispatch**:
The explicit request, from the TUI/CLI or later the dispatcher, to start
floatilla working on a work item.
_Avoid_: trigger, kick off, submit

**Checkpoint**:
A structured comment on a work item that records the lifecycle step reached,
what's done, the decisions made and what's next.
_Avoid_: status update, progress note

**Handoff**:
Passing a work item from a local session to the stack, using a checkpoint and
a dispatch that resumes from it.

**Needs you**:
A work item waiting on the developer, usually for answers to a refiner's
round of questions.
_Avoid_: blocked, paused

**Stalled**:
A work item with no events for longer than the time limit for its current
stage.
_Avoid_: stuck, hung

**Intervention**:
A manual action by the developer on a work item or PR, recorded as an event
with `actor: human`.

## Flow

**Event**:
A typed, immutable fact on the bus, carrying correlation, causation, hop
count and trace context.
_Avoid_: message, notification

**Source**:
A container that turns one external system's changes into events and carries
out that system's actions.
_Avoid_: adapter, integration, connector

**Action**:
A requested write to an external system (comment, transition, merge, revert),
carried out by its source.

**Rule**:
A versioned condition and outcome evaluated by a daemon: on an event, when a
condition holds, either dispatch a run or request an action.
_Avoid_: trigger, workflow step

**Daemon**:
The service that evaluates rules against events.
_Avoid_: dispatcher (that name is reserved for the future automatic picker)

**Dispatcher**:
A future component that picks work items and dispatches them automatically.

**Correlation**:
The thread that links every event, run and PR belonging to one work item.

**Hop**:
The number of rule-caused steps since the originating human event. Used to
guard against loops.

## Agents

**Agent kind**:
A role an agent plays: story-readiness, refiner, code-worker, ci-fixer,
reviewer or amender.
_Avoid_: agent type, bot

**Agent definition**:
The versioned file that configures an agent kind: harness, model, prompt,
skills, result schema, allow-lists, budget, timeout and caps.

**Run**:
One execution of an agent kind in a sandbox. It runs once and ends with a
typed result.
_Avoid_: session, job, task

**Sandbox**:
The container a run executes in. It holds no secrets.

**Sidecar**:
The process outside the sandbox that bridges the bus, enforces egress,
injects credentials and uploads transcripts.
_Avoid_: supervisor (the POC term)

**Runner**:
The process inside the sandbox that drives a harness and produces the run's
result and transcript.

**Harness**:
The agent SDK a runner drives, for example the Claude Agent SDK.
_Avoid_: engine, provider

**Launcher**:
The service that takes run requests from the queue and starts a sandbox and
sidecar pair for each.

**CI fixer**:
The agent kind that repairs a floatilla PR whose CI has failed, so that review only ever sees green builds.
_Avoid_: build fixer, CI bot

**Review finding**:
One issue the reviewer reports, with severity, location and recommendation.
A **pattern finding** covers every occurrence of the same issue.

**Review cycle**:
One review → amend round on a PR. The number of cycles is capped.

## Quality

**Definition of good**:
The rubric for an agent kind, kept in the human-only rubrics repo, that runs
are scored against.
_Avoid_: success criteria, eval

**Definition of ready**:
The criteria a work item must meet before coding starts.

**Episode**:
A replayable record of one run's inputs (event, repo commit, recorded tool
input and output) and its outcome.

**Backtest**:
Evaluating a candidate change against past episodes. It's either a **rules
replay** (deterministic decisions) or an **agent replay** (re-runs in lab).

**Lab**:
The isolated environment for backtests, where actions are recorded and never
executed.

**Divergence**:
A measured drift of an agent kind's scores from its baseline, checked every X
runs or every N days.

**Outcome label**:
A later real-world result (revert, rejected PR, bounced ticket,
intervention) attached to a past run.

**Kill switch**:
A control setting that stops runs or actions: global, per repo or per agent
kind. A **fuse** is a kill switch that trips automatically.

**Merge-watch**:
Monitoring main after an autonomous merge, with an automatic revert if it
regresses.
