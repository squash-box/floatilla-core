# M0: Foundations

## Problem Statement

The POC is being discarded. Before any desk can build v2 in parallel, three
things have to exist:

- clean repos;
- a single shared contract that all three desks build against;
- a local stack that starts with one command.

The GitHub identities for autonomous review and merge also have to exist.
Without these, the desks would invent incompatible message shapes and the
first end-to-end loop couldn't be tested.

## Solution

1. Tag the POC and start fresh in the five repos.
2. Define the v2 contract in protobuf.
3. Provide a Docker Compose stack: NATS JetStream, Postgres, and an optional
   observability profile (`grafana/otel-lgtm`).
4. Publish the generated Go and TypeScript code for the other repos to use.
5. Write a step-by-step guide for creating the three GitHub Apps.

## User Stories

1. As the developer, I want the POC preserved under a `poc-final` tag, so that
   I can refer back to it after `main` starts fresh.
2. As the developer, I want `floatilla-agents`, `floatilla-cli`,
   `floatilla-skills` and `floatilla-rubrics` created under squash-box on
   GitHub, so that each desk has a home.
3. As a desk, I want one versioned protobuf contract, so that the services and
   the runner exchange messages with the same shapes.
4. As a desk, I want generated Go and TypeScript code that I can depend on,
   so that I never hand-write message types.
5. As a contract maintainer, I want `buf lint` and `buf breaking` in CI, so
   that a change can't silently break another repo.
6. As a rule author, I want every event payload to be a typed message, so
   that rule conditions are type-checked when they load.
7. As an operator, I want the `Event` envelope to carry a deterministic ID,
   correlation ID, causation ID, hop count, trace context, env, deployment,
   rule ID and version, and agent version, so that every event can be traced,
   deduplicated and backtested.
8. As the developer, I want `docker compose up` to start the core
   infrastructure locally, so that the stack needs no cloud.
9. As the developer, I want an opt-in observability profile, so that I can see
   traces, metrics and logs in Grafana when I need them.
10. As the developer, I want a guide for creating `floatilla-coder`,
    `floatilla-reviewer` and `floatilla-merger` with the right permissions,
    so that agents have separate identities for writing, reviewing and
    merging.
11. As the developer, I want branch protection and a merge queue configured
    on the floatilla repos, so that autonomous merges are safe from the
    first loop onwards.
12. As a desk, I want the bus layout (streams, KV buckets, subject grammar)
    defined in one place, so that every component uses the same names.
13. As a desk, I want each repo to have CI for build, test and lint, so that
    agent-written PRs have checks to pass.
14. As the developer, I want the Matt Pocock skills and the floatilla-skills
    plugin enabled in every repo, so that local sessions share the same
    workflow.

## Implementation Decisions

- **Contract modules**, in floatilla-core:
  - `event`: envelope plus typed payloads (oneof);
  - `run`: `RunRequest`, `RunInit` with the context pack (plus the
    definition of ready for readiness and refiner runs), lifecycle events,
    typed results per agent kind, `RunManifest`, and the transcript entry
    schema;
  - `action`: `ActionRequest` / `ActionResult`, carrying the requesting agent
    kind or rule, and preconditions such as `expected_head_sha`;
  - `agentdef`: the schema for agent definition files;
  - `gateway`: the Connect service for the CLI;
  - `control`: kill switches and autonomy settings.
- **Event ID** is `hash(source, entity, entity revision, change)`, so the same
  change seen twice produces the same ID.
- **Payloads at M0:**
  - GitHub: pull request opened, synchronized, ready_for_review, closed or
    merged; review submitted, including `reviewer_role` derived from the app
    identity; check suite completed; merge queue entry.
  - Plane: comment created; issue updated.
  - CLI: dispatch, handoff and PR action.
  - Schedule tick.
  - Floatilla: work item stalled, divergence detected, smoke requested.
  - Agent: started, progress, completed (typed result), failed
    (lost / timeout / error).
  - Action: completed, failed.
- **Typed results:**
  - readiness: `ready | not_ready` plus the criteria that failed;
  - refiner: `waiting` with a **typed question round** (each question with
    its recommended answer, plus the comment ID it was posted as), or
    `refined`;
  - code-worker: branch, PR, checkpoint;
  - reviewer: verdict plus findings (severity, location, recommendation,
    optional patch, occurrence count for pattern findings);
  - amender: findings resolved and findings deferred;
  - ci-fixer: `fixed | gave_up`, plus a diagnosis.
- **Streams:** SRC, AGENT, ACTIONS, RUNS, LOG, DLQ. **KV buckets:** cursors,
  seen, keys, links, runs, control. Lab traffic uses the `lab.` prefix.
- **Generated code** is published to GitHub Packages (npm) plus git tags (Go
  module and buf input), consumed by agents and cli. No Buf Schema
  Registry.
- **Compose:** nats, postgres, and an `observability` profile with otel-lgtm.
  Service containers are added by later milestones.
- **GitHub Apps:** the coder can write contents and pull requests; the
  reviewer can write pull request reviews only; the merger can manage merges
  and write contents for reverts. Rulesets require the reviewer app's approval
  and the CI checks, and the merge queue is on.
- **Repos:** floatilla-core's `main` is cleared and reset after the
  `poc-final` tag. The code the desks copied during the pre-spec attempt is
  deleted.

## Testing Decisions

- The contract is tested by round-trip and compatibility checks: `buf
  breaking` against the last tag, plus golden JSON fixtures for every payload
  type, used later by the fake sources.
- The bus layout is tested by provisioning streams and KV in an embedded NATS
  server, and checking that subjects route to the expected streams.
- The compose stack is tested with a smoke script: it comes up healthy, and a
  message published to SRC is readable.

## Out of Scope

- Any service logic: the sources, daemon, launcher and so on start in M1.
- Cloud deployment.

## Further Notes

- **Blocks everything else.** M0's contract ticket blocks every ticket in M1
  and later.
- Account-level work is one `ready-for-human` ticket, **Account setup**:
  create the four new repos, create and install the three GitHub Apps,
  configure rulesets and the merge queue on all five repos, and run the spike
  on whether a GitHub App's approval counts toward required reviews.
- Amended by the ticket review (rounds 7–8): see
  `amendments-ticket-review.md`.
