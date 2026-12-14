# floatilla-core: proposed ticket breakdown (core desk)

Status: approved 2026-12-13 with the amendments in
`docs/specs/amendments-ticket-review.md` (revised below), then published to
Plane (see the Published table at the end).
Source specs: FLOAT-24 (overview), FLOAT-25 (M0) to FLOAT-30 (M5), plus
`GLOSSARY.md`, `docs/adr/` and `floatilla-cli/docs/tui-design-brief.md`.

Conventions:
- Every ticket targets **floatilla-core** only.
- Every ticket is verified at the **bus seam**: an embedded NATS server, fake
  GitHub and Plane APIs replaying fixtures, and the scripted harness. A test
  never reaches into another component's internals.
- Status is `ready-for-agent` unless it says `ready-for-human`.
- **Cross-desk needs** name a capability, never a ticket ID.
- Every new service ticket also adds its container to the compose stack, so
  `docker compose up` keeps working at each step.

---

## M0: Foundations (FLOAT-25)

### CORE-01: Tag the POC and reset main to a v2 skeleton with CI
- **Milestone:** M0
- **Blocked by:** none
- **Cross-desk needs:** none
- **Status:** ready-for-agent. The developer must confirm before the `poc-final` tag is pushed and the reset PR is merged.
- **Delivers:**
  - The POC is preserved under the `poc-final` tag.
  - `main` is cleared to an empty v2 skeleton, which deletes the stale pre-spec drafts (v2 protos, `internal/bus/v2`, `docs/contract-v2.md`).
  - The skeleton has a Go module, buf config, a Makefile and CI for build, test and lint.
  - The Matt Pocock skills plugin is enabled in the project settings.
  - The docs, glossary and ADRs are kept.
- **Acceptance criteria:**
  - [ ] `poc-final` points at the last POC commit on `main`.
  - [ ] `main` contains no POC code. The docs, `GLOSSARY.md`, `docs/adr/` and `CLAUDE.md` remain.
  - [ ] CI runs build, test, lint and gofmt on every PR, and passes on the skeleton.
  - [ ] The project settings enable the Matt Pocock skills plugin, with a placeholder note for `floatilla-skills` (added once it exists, M3).

### CORE-02: v2 contract (protobuf) with golden fixtures and compatibility checks
- **Milestone:** M0
- **Blocked by:** CORE-01
- **Cross-desk needs:** review of the message shapes by the agents and cli desks before merge
- **Delivers:** the single versioned contract in the modules `event`, `run`, `action`, `agentdef`, `gateway` and `control`. It covers:
  - the envelope, with deterministic ID, correlation, causation, hop, trace context, env, deployment, rule ID/version and agent version;
  - typed payloads for every M0 event:
    - GitHub: PR opened, synchronize, ready_for_review, closed or merged; review submitted with `reviewer_role`; check suite completed; merge queue entry;
    - Plane: comment created, issue updated;
    - CLI: dispatch, handoff, PR action;
    - schedule tick;
    - floatilla: work item stalled, divergence detected;
    - agent: started, progress, completed, failed (lost, timeout, error);
    - action: completed, failed;
  - typed results for readiness, refiner, code-worker, reviewer (findings with severity, location, recommendation, optional patch, occurrence count) and amender;
  - `RunRequest`, `RunInit` with context pack, and `RunManifest`;
  - `ActionRequest`/`ActionResult` with requester and preconditions;
  - the agent definition schema;
  - the gateway service;
  - control settings;
  - the **transcript entry schema** (the TUI renders it; the sidecar ↔ runner protocol stays internal to the agents desk);
  - the **ci-fixer** typed result (`fixed` or `gave_up`, with a diagnosis);
  - **typed refiner rounds**: the refiner's `waiting` result carries the structured round (questions, each with its recommended answer);
  - the **definition of ready** as a `RunInit` field for readiness and refiner runs;
  - the **smoke.requested** event and the actions `open_pull_request`, `update_pull_request`, `rerun_failed_jobs` and `create_check_run`;
  - gateway calls `GetStackStatus` and `SearchTickets`.
- **Acceptance criteria:**
  - [ ] `buf lint` passes. `buf breaking` runs in CI against the latest contract tag.
  - [ ] One golden JSON fixture per payload type, each round-tripping through the generated Go types (fixtures are reused by the fake sources).
  - [ ] Every payload type declares the bus subject it is published on, and a test fails if one is missing.
  - [ ] The deterministic event ID function is specified (algorithm and inputs) and has tests, so the TS runner can match it.
  - [ ] A short contract guide in `docs/` covers the subject grammar and how to change the contract.

### CORE-03: Publish the generated Go and TypeScript code
- **Milestone:** M0
- **Blocked by:** CORE-02
- **Cross-desk needs:** agents and cli confirm they can consume the published packages
- **Delivers:** a release workflow. Tagging the contract publishes the npm package of the generated code to GitHub Packages, and the git tag serves as the Go module version and the buf input for `buf breaking` in the other repos. No Buf Schema Registry.
- **Acceptance criteria:**
  - [ ] A contract tag produces a Go module version that `go get` can fetch from a scratch module.
  - [ ] The same tag produces an npm package version that a scratch TS project can install and import.
  - [ ] Another repo can run `buf breaking` against the tagged contract.
  - [ ] The release steps are documented.

### CORE-04: Bus layout: streams, KV buckets, object store and subject grammar
- **Milestone:** M0
- **Blocked by:** CORE-02
- **Cross-desk needs:** none
- **Delivers:** one place that defines and provisions:
  - streams SRC, AGENT, ACTIONS, RUNS, LOG and DLQ, each with age and size limits;
  - KV buckets cursors, seen, keys, links, runs and control (plus a lease bucket for the daemon's per-subject lease);
  - the transcript object store;
  - the `lab.` namespace;
  - subject builders and publish helpers that set the msg ID and trace headers.
- **Acceptance criteria:**
  - [ ] An embedded-NATS test provisions the layout twice (idempotent).
  - [ ] Publishing one sample per payload type lands in the expected stream; `lab.` subjects land only in lab streams.
  - [ ] A duplicate msg ID inside the window is not stored twice.
  - [ ] Work-queue and multi-consumer semantics are proven for RUNS and ACTIONS (the ledger and archiver must also read actions).

### CORE-05: Local compose stack with an observability profile and smoke script
- **Milestone:** M0
- **Blocked by:** CORE-04
- **Cross-desk needs:** none
- **Delivers:** `docker compose up` starts NATS JetStream, Postgres and a one-shot bus-provisioning container. `--profile observability` adds `grafana/otel-lgtm`. A smoke script checks the stack.
- **Acceptance criteria:**
  - [ ] The smoke script brings the stack up and waits for healthy.
  - [ ] The smoke script publishes an event to SRC and reads it back.
  - [ ] With the profile, Grafana answers on :3000 and OTLP on :4317/:4318. Without it, nothing requires them.
  - [ ] The smoke script runs in CI.

### CORE-06: Guide for the three GitHub Apps, rulesets and merge queue
- **Milestone:** M0
- **Blocked by:** CORE-01
- **Cross-desk needs:** none
- **Delivers:** a step-by-step guide covering:
  - creating `floatilla-coder` (contents and pull requests write), `floatilla-reviewer` (pull request reviews only) and `floatilla-merger` (merges, and contents for reverts);
  - installing them;
  - the ruleset (reviewer-app approval plus required CI checks);
  - enabling the merge queue;
  - where each private key goes (source-github only).
- **Acceptance criteria:**
  - [ ] The guide lists the exact permission set and subscribed events per App.
  - [ ] The guide gives the ruleset settings and merge-queue settings for a floatilla repo.
  - [ ] It includes a verification checklist the developer can tick after setup.

### CORE-07: removed (replaced by CORE-57, Account setup)

### CORE-57: Account setup
- **Milestone:** M0
- **Blocked by:** CORE-06
- **Cross-desk needs:** none (this ticket owns setup for every desk)
- **Status:** **ready-for-human** (account-level: repos, Apps, installations, rulesets)
- **Delivers:**
  - the repos `floatilla-agents`, `floatilla-cli`, `floatilla-skills` and `floatilla-rubrics` exist under squash-box;
  - the three GitHub Apps exist and are installed;
  - rulesets and the merge queue are configured on all 5 repos;
  - a recorded answer to the spike: does a GitHub App's approving review count toward required approvals under rulesets? If not, the fallback is that the reviewer posts a required status check.
- **Acceptance criteria:**
  - [ ] All five repos exist, with the Apps installed where the guide says.
  - [ ] The guide's verification checklist is complete for each repo.
  - [ ] The spike result is recorded in an ADR, and CORE-06's guide is updated if the fallback is needed.

---

## M1: First loop (FLOAT-26)

### CORE-08: Bus-seam test harness: fake GitHub API, fixture replay and action recorder
- **Milestone:** M1
- **Blocked by:** CORE-04
- **Cross-desk needs:** none
- **Delivers:** reusable test support that every later ticket tests with:
  - embedded NATS with the layout;
  - a fake GitHub HTTP API scripted from golden fixtures (ETags, 304s, rate-limit headers);
  - a recorder that captures and asserts published events and actions in order.
- **Acceptance criteria:**
  - [ ] A sample test drives a scripted PR through the fake API and asserts on recorded bus traffic.
  - [ ] The fake API serves 304s for unchanged resources and can simulate a 429 or a secondary rate limit.

### CORE-09: Daemon skeleton: typed rules dispatch runs exactly once
- **Milestone:** M1
- **Blocked by:** CORE-04
- **Cross-desk needs:** none
- **Delivers:** `floatilla-daemon` with:
  - YAML rules loaded, CEL conditions type-checked against the payload protos at load time;
  - a `run:` outcome that publishes a `RunRequest` to RUNS with the trigger, args, rule ID/version, correlation and hop + 1;
  - idempotency keys with states claimed → dispatched → done (epoch in the key);
  - the trigger acked only after the publish ack.
- **Acceptance criteria:**
  - [ ] A rule that references a missing field fails at startup.
  - [ ] A dispatch event produces one `RunRequest`, and a redelivered or duplicate event produces none.
  - [ ] A crash after claiming (simulated) is retried when the claim expires.
  - [ ] A runtime CEL error goes to `dlq.rules`.
  - [ ] The rules version is the commit SHA of the rules file.

### CORE-10: Daemon actions and loop guards
- **Milestone:** M1
- **Blocked by:** CORE-09
- **Cross-desk needs:** none
- **Delivers:**
  - a `do:` outcome that publishes an `ActionRequest` with requester (rule);
  - a hop limit (DLQ `loop`);
  - per-correlation limits per rule, including the review-cycle cap;
  - a "cap reached" event that flags the work item;
  - a lease per subject, so two events for one PR are never decided concurrently.
- **Acceptance criteria:**
  - [ ] An event at `hop > max_hops` goes to `dlq.loop` and nothing is dispatched.
  - [ ] The (n+1)th firing for one correlation is refused, and a cap-reached event is published.
  - [ ] Two concurrent events on one subject are decided one after the other (test with forced interleaving).

### CORE-11: source-github ingest by polling
- **Milestone:** M1
- **Blocked by:** CORE-04, CORE-08
- **Cross-desk needs:** none
- **Delivers:** `source-github`:
  - polls owned repos with ETag / `If-None-Match` (target ~5 s, adaptive to rate limits), using a token bucket per installation;
  - normalises the M0 GitHub payloads with deterministic IDs and dedupes through KV `seen`;
  - keeps cursors in KV;
  - drops events for repos it doesn't own;
  - derives `reviewer_role` from the App identity;
  - marks untrusted (fork or non-member) PRs.
- **Acceptance criteria:**
  - [ ] A scripted PR lifecycle on the fake API (open, push, review, check suite, queue, merge) yields exactly the expected typed events.
  - [ ] Re-polling unchanged state publishes nothing and costs only 304s.
  - [ ] A restart resumes from the cursors without duplicates.
  - [ ] An approval from `floatilla-reviewer` carries `reviewer_role = reviewer`, and a human approval doesn't.
  - [ ] Unowned repos are ignored.

### CORE-12: source-github actions: comment, review, pull requests and enqueue_merge
- **Milestone:** M1
- **Blocked by:** CORE-11
- **Cross-desk needs:** none
- **Delivers:**
  - a durable consumer on `actions.github.>` that checks env == prod, ownership, and the allow-list per agent kind or rule (for example, the reviewer may comment and review, never merge);
  - the verbs `comment`, `review` (as the reviewer App), `open_pull_request` and `update_pull_request` (as the coder App; PRs are opened only through this action) and `enqueue_merge` (pinned to `expected_head_sha`, merge queue or auto-merge fallback);
  - replies with action completed or failed;
  - a record mode.
- **Acceptance criteria:**
  - [ ] Each verb hits the fake API with the right App identity and publishes `completed`.
  - [ ] A PR opened through `open_pull_request` from branch `FLOAT-n/…` gets the `[FLOAT-n]` title and its PR number in the result.
  - [ ] A disallowed requester, an unowned repo or a non-prod env is refused with a `failed` reason and no API call.
  - [ ] `enqueue_merge` with a stale head SHA is refused.
  - [ ] A redelivered action doesn't repeat the API call.
  - [ ] Record mode logs without calling the API.

### CORE-13: Agent definition registry
- **Milestone:** M1
- **Blocked by:** CORE-09
- **Cross-desk needs:** agents: `agents/<kind>.yaml` definitions for code-worker, reviewer, amender and ci-fixer (mounted into the stack)
- **Delivers:**
  - loads the `agents/<kind>.yaml` files, mounted from floatilla-agents at a pinned commit;
  - validates them against the `agentdef` schema;
  - computes `agent_version` (commit + content hash + harness + model);
  - the daemon resolves `agent_version` when it dispatches and stamps it on the `RunRequest`;
  - exposes image, budget, timeout, egress and action allow-lists, and the cycle cap to the launcher, daemon and sources.
- **Acceptance criteria:**
  - [ ] An invalid definition fails at startup with a clear error.
  - [ ] Changing a definition's content changes `agent_version`.
  - [ ] Fixtures for the four M1 kinds (code-worker, reviewer, amender, ci-fixer) load.
  - [ ] Every `RunRequest` the daemon publishes carries the resolved `agent_version` and the pinned commit.

### CORE-14: Launcher: RUNS consumer starting sidecar + sandbox pairs
- **Milestone:** M1
- **Blocked by:** CORE-04, CORE-13
- **Cross-desk needs:** agents: sidecar and sandbox images, and the launch contract (env, mounts, network expectations) for the pair
- **Delivers:** the `launcher` service:
  - consumes RUNS with a concurrency cap (default 4);
  - starts the sidecar and sandbox as a pair through a runtime interface, plain Docker by default, on an isolated network where the sidecar is the only way out;
  - passes `RunInit` to the sidecar;
  - writes `RunState` to KV `runs`.
- **Acceptance criteria:**
  - [ ] With a fake runtime, 10 run requests never have more than 4 running, and all eventually start.
  - [ ] With the Docker runtime in an integration test, the sandbox container has no route except through the sidecar.
  - [ ] `RunState` reflects queued → starting → running → ended.

### CORE-15: Run-scoped NATS credentials for the sidecar
- **Milestone:** M1
- **Blocked by:** CORE-05, CORE-14
- **Cross-desk needs:** agents: the sidecar connects with the credentials it is given
- **Delivers:**
  - NATS auth in compose (accounts/nkeys).
  - The launcher mints per-run credentials. They may publish only `agent.<kind>.*`, `log.<run_id>` and agent actions for that run, and subscribe only to what the run needs.
  - The credentials are revoked or expire when the run ends.
- **Acceptance criteria:**
  - [ ] An embedded-NATS test shows run credentials can't publish another run's subjects, `src.>` or `actions.github.enqueue_merge`.
  - [ ] Expired credentials are rejected.

### CORE-16: mint_token: scoped git credentials for the sidecar
- **Milestone:** M1
- **Blocked by:** CORE-12, CORE-15
- **Cross-desk needs:** agents: the sidecar's git reverse proxy requests the token and uses it (no git token ever enters the sandbox)
- **Delivers:** a `mint_token` action, allowed for the sidecar only. It mints a short-lived `floatilla-coder` installation token scoped to one repo, with contents and pull-request permissions. The token reaches the requesting sidecar by request/reply on its run-scoped inbox, never through a stream, and never enters the sandbox.
- **Acceptance criteria:**
  - [ ] The minted token is scoped to the one repo and expires.
  - [ ] A request from anything other than a run's sidecar is refused.
  - [ ] No stream or KV entry contains the token (asserted by scanning the bus in the test).

### CORE-17: Launcher watchdog and StopRun
- **Milestone:** M1
- **Blocked by:** CORE-14
- **Cross-desk needs:** agents: the sidecar heartbeats into KV `runs` every 15 s
- **Delivers:**
  - A sweep publishes `agent.<kind>.failed` with reason `lost` (stale heartbeat or dead container) or `timeout` (past the definition's timeout).
  - A stop request on a run's `RunState` stops the pair and the run fails as stopped.
- **Acceptance criteria:**
  - [ ] Killing a fake container yields `failed{lost}`.
  - [ ] A run past its timeout yields `failed{timeout}`.
  - [ ] A stop request ends the run within one sweep interval.

### CORE-18: Ledger: Postgres projection of work items, runs and events
- **Milestone:** M1
- **Blocked by:** CORE-05
- **Cross-desk needs:** agents: `RunManifest` and transcript written per run (schema from the contract)
- **Delivers:** the `ledger` service:
  - consumes SRC, AGENT and ACTIONS;
  - folds them by correlation into work items, runs, an event index and manifests, with migrations;
  - tracks per-correlation cost, flagging estimated subscription cost;
  - derives a basic stage and status for M1;
  - can be rebuilt by replaying the streams.
- **Acceptance criteria:**
  - [ ] Replaying a fixture stream produces the expected rows. Replaying it again changes nothing.
  - [ ] Dropping the DB and rebuilding from the streams gives identical results.
  - [ ] The cost total for a correlation equals the sum of its runs, with estimated cost kept separate.

### CORE-19: Context pack in RunInit (v1)
- **Milestone:** M1
- **Blocked by:** CORE-14, CORE-18
- **Cross-desk needs:** agents: the runner reads the context pack from `RunInit`
- **Delivers:** the launcher puts a context pack, read from the ledger, into each `RunInit`. It holds:
  - the triggering event;
  - the linked PR;
  - summaries and typed results of earlier runs on the correlation.

  The reviewer's pack excludes the coder's transcript and reasoning (story, diff and CI results only).
- **Acceptance criteria:**
  - [ ] An amender run's `RunInit` contains the latest reviewer findings.
  - [ ] A reviewer run's `RunInit` contains no transcript or summary from code-worker or amender runs.
  - [ ] The pack has a size limit and a `truncated` flag.

### CORE-20: Gateway: Dispatch and WatchEvents
- **Milestone:** M1
- **Blocked by:** CORE-04
- **Cross-desk needs:** cli: the Connect client for Dispatch and the event flow view
- **Delivers:** the `gateway` Connect service with:
  - `Dispatch`, which publishes `src.cli.dispatch` with `actor: human`;
  - `WatchEvents`, which streams bus events with subject, work item and env filters.
- **Acceptance criteria:**
  - [ ] A Connect client's Dispatch for FLOAT-n results in a typed dispatch event on SRC.
  - [ ] WatchEvents delivers new events live, respects its filters, and survives a NATS reconnect.

### CORE-21: Gateway: ListWorkItems, GetWorkItem and StopRun
- **Milestone:** M1
- **Blocked by:** CORE-17, CORE-18, CORE-20
- **Cross-desk needs:** cli: the work list view
- **Delivers:** ledger-backed queries for the work list and a work item's runs, plus StopRun through the launcher's stop mechanism.
- **Acceptance criteria:**
  - [ ] After a fixture replay, ListWorkItems returns items with stage, status, active agent, PR, cycle count and cost.
  - [ ] GetWorkItem returns its runs.
  - [ ] StopRun ends a running fake run.

### CORE-22: M1 rule set and per-work-item cost budget
- **Milestone:** M1
- **Blocked by:** CORE-10, CORE-18
- **Cross-desk needs:** agents: typed results for code-worker, reviewer and amender as defined in the contract
- **Delivers:** the shipped rules:
  - dispatch → code-worker;
  - CI green (`check_suite.completed`, success) on the head commit of a floatilla-written or adopted PR → reviewer. Every new commit, including the amender's, goes push → CI → reviewer;
  - changes requested by the reviewer App → amender, up to the cap;
  - approved by the reviewer App → `enqueue_merge` pinned to the head SHA;
  - cap reached → item flagged.

  A per-correlation cost budget, read from the ledger, stops a runaway chain.
- **Acceptance criteria:**
  - [ ] Rule tests against fixtures assert each transition.
  - [ ] A human approval doesn't merge.
  - [ ] A push after approval (new head SHA) triggers a new review after CI, not a merge.
  - [ ] Opening a PR or pushing to it does not start the reviewer until CI is green on that head.
  - [ ] Exceeding the budget stops further dispatch for that work item, with an event.

### CORE-23: Observability: one trace per work item
- **Milestone:** M1
- **Blocked by:** CORE-05, CORE-09, CORE-11, CORE-14, CORE-18, CORE-20
- **Cross-desk needs:** agents: the sidecar and runner propagate `traceparent` and export OTLP
- **Delivers:**
  - OTLP traces, metrics and logs from every core service. `traceparent` is carried over the bus, so correlation is the trace and causation the parent span.
  - Structured logs carry trace, run and correlation IDs.
  - Base Grafana dashboards (rule fires, runs, cost, action failures, bus lag) are provisioned in the observability profile.
  - Export fails quietly when the profile is off.
- **Acceptance criteria:**
  - [ ] An in-memory exporter test shows a fake dispatch → run → action chain as one trace with correct parent links.
  - [ ] Services run normally with no collector.

### CORE-24: End-to-end first-loop flow test in CI
- **Milestone:** M1
- **Blocked by:** CORE-08, CORE-12, CORE-16, CORE-17, CORE-19, CORE-21, CORE-22, CORE-59
- **Cross-desk needs:** agents: the scripted harness in the runner image, a sidecar runnable in CI, and the ci-fixer definition
- **Delivers:** a CI test that runs the full loop: dispatch → code-worker → PR on fake GitHub → CI green → reviewer → changes requested → amender → CI green → approve → enqueue merge → merged. It uses the scripted harness and the real core services.
- **Acceptance criteria:**
  - [ ] The asserted event sequence includes exactly one amend cycle.
  - [ ] A second scenario hits the cycle cap and flags the item.
  - [ ] A third scenario has red CI: failed jobs are re-run once, then ci-fixer pushes a fix, then the reviewer runs on green.
  - [ ] Injected duplicate events and redeliveries start no extra runs.
  - [ ] Every run has a manifest and transcript.
  - [ ] The whole flow is one trace.

### CORE-25: removed (replaced by CORE-58, Smoke repo)

### CORE-58: Smoke repo
- **Milestone:** M1
- **Blocked by:** CORE-57
- **Cross-desk needs:** none
- **Status:** **ready-for-human** (account-level: repo creation, App installation, workflow, local secret)
- **Delivers:**
  - a throwaway repo with the Apps installed, its ruleset and merge queue;
  - a scheduled GitHub Actions workflow in it that fires a dispatch event (no secrets);
  - the Claude subscription secret configured on the developer's machine for the local stack. No secret leaves the laptop.
- **Acceptance criteria:**
  - [ ] The repo exists with the ruleset and merge queue, and the Apps installed.
  - [ ] The scheduled workflow runs and its dispatch event is visible in the repo's Actions history.
  - [ ] The local stack reads the subscription secret from the developer's machine.

### CORE-26: Smoke test trigger and live smoke rule
- **Milestone:** M1
- **Blocked by:** CORE-11, CORE-24, CORE-58
- **Cross-desk needs:** agents: real code-worker, reviewer and amender definitions using the Claude harness
- **Delivers:**
  - `source-github` recognises the smoke repo's scheduled workflow dispatch and verifies where it came from (actor `github-actions[bot]`, repo, workflow) before emitting `smoke.requested`;
  - a rule dispatches a canned ticket against the throwaway repo on the real subscription;
  - the outcome (merged PR, or failure with the trace ID) is recorded and visible in the work list.
- **Acceptance criteria:**
  - [ ] With the fake API, a dispatch event from the right workflow yields one `smoke.requested`; one from another actor, repo or workflow yields nothing.
  - [ ] A live run against the smoke repo ends in a merged PR, or fails with the trace ID and transcripts attached.
  - [ ] The run's cost is recorded as estimated.
  - [ ] Documented: in the cloud, the workflow will call the gateway's `Dispatch` with an API key instead.

### CORE-59: CI-fixer rules and rerun_failed_jobs
- **Milestone:** M1
- **Blocked by:** CORE-12, CORE-22
- **Cross-desk needs:** agents: the ci-fixer agent definition (input: failure logs, diff and ticket; typed result `fixed` or `gave_up` with a diagnosis)
- **Delivers:**
  - a `source-github` verb `rerun_failed_jobs`;
  - rules: CI fails on a PR floatilla wrote or adopted → re-run the failing jobs once (to rule out flaky tests) → still red → ci-fixer run;
  - a configurable attempt cap (default 3), after which the work item is flagged stalled;
  - the ci-fixer's pushed fix goes through CI → reviewer like any other commit.
- **Acceptance criteria:**
  - [ ] Red CI produces exactly one rerun action before any ci-fixer run.
  - [ ] Red after the rerun starts ci-fixer; green after the rerun starts the reviewer.
  - [ ] The (cap+1)th failure flags the item as stalled instead of starting ci-fixer.
  - [ ] PRs not written or adopted by floatilla are ignored.

### CORE-60: Gateway GetStackStatus
- **Milestone:** M1
- **Blocked by:** CORE-14, CORE-18, CORE-20
- **Cross-desk needs:** cli: the TUI header (V0)
- **Delivers:** `GetStackStatus` returns bus and service health, concurrency in use and the cap, the global pause flag, and the subscription usage estimate.
- **Acceptance criteria:**
  - [ ] With 3 fake runs active and a cap of 4, it reports `3/4`.
  - [ ] Setting the pause key in KV `control` shows the pause flag.
  - [ ] The usage estimate matches the ledger's estimated cost for the current window.
  - [ ] A stopped service is reported unhealthy.

### CORE-61: SearchTickets through a minimal source-plane
- **Milestone:** M1
- **Blocked by:** CORE-08, CORE-20
- **Cross-desk needs:** cli: the dispatch dialog (V6)
- **Delivers:**
  - a minimal `source-plane` container, the only holder of the Plane credentials, answering ticket searches over request/reply;
  - the gateway's `SearchTickets` (key or text) calls it;
  - the harness gains a fake Plane API.
- **Acceptance criteria:**
  - [ ] Searching by key and by text returns the expected FLOAT tickets from the fake API.
  - [ ] Only the FLOAT project is searched.
  - [ ] The gateway holds no Plane credential.

---

## M2: Plane loop (FLOAT-27)

### CORE-27: source-plane ingest
- **Milestone:** M2
- **Blocked by:** CORE-61
- **Cross-desk needs:** none
- **Delivers:**
  - `source-plane` polls the FLOAT project with cursors (target ~5 s, within rate limits).
  - It publishes the typed comment-created and issue-updated events with deterministic IDs and dedupe.
  - It builds on the minimal source-plane and fake Plane API from CORE-61.
- **Acceptance criteria:**
  - [ ] A scripted comment and state change on the fake API yield exactly the expected events.
  - [ ] A restart resumes without duplicates.
  - [ ] Other projects are ignored.

### CORE-28: source-plane actions: transition, comment, create_subissue and link
- **Milestone:** M2
- **Blocked by:** CORE-27
- **Cross-desk needs:** none
- **Delivers:** a consumer on `actions.plane.>` with the same checks as GitHub (env, ownership, allow-list). It handles the four verbs and replies completed or failed. Comments carry the action ID, so a redelivery never posts twice.
- **Acceptance criteria:**
  - [ ] Each verb hits the fake API.
  - [ ] A redelivered comment action posts once.
  - [ ] A disallowed requester is refused with a reason.

### CORE-29: Linker: one correlation per work item across Plane and GitHub
- **Milestone:** M2
- **Blocked by:** CORE-11, CORE-27
- **Cross-desk needs:** none
- **Delivers:** links from subject to correlation, written when first seen. They come from:
  - branch `FLOAT-n/…`;
  - PR title `[FLOAT-n]`;
  - Plane links.

  The relationship is many-to-many. Both sources fill in `correlation_id` from the links.
- **Acceptance criteria:**
  - [ ] A PR on branch `FLOAT-7/x` carries the FLOAT-7 correlation.
  - [ ] A PR linked to two tickets is recorded against both.
  - [ ] An unlinked PR is its own correlation.

### CORE-30: Definition of ready in RunInit for readiness and refiner runs
- **Milestone:** M2
- **Blocked by:** CORE-13, CORE-19
- **Cross-desk needs:** agents: the story-readiness and refiner definitions consume the criteria from `RunInit`
- **Delivers:** core loads the definition-of-ready criteria from mounted config (a stand-in until M4 wires in `floatilla-rubrics`). It passes them in `RunInit` to story-readiness and refiner runs, and records their version in the manifest. The definition of ready is visible to these runs; the rubrics that score them stay hidden (ADR-0010 as amended).
- **Acceptance criteria:**
  - [ ] Readiness and refiner runs' `RunInit` contain the criteria and their version.
  - [ ] No other agent kind receives them, and no run receives any scoring rubric.

### CORE-31: Plane state write-back rules
- **Milestone:** M2
- **Blocked by:** CORE-22, CORE-28
- **Cross-desk needs:** none
- **Delivers:** rules that keep Plane in step with floatilla:
  - dispatched → In Progress;
  - waiting → Needs you;
  - PR opened → In review;
  - merged → Done.
- **Acceptance criteria:**
  - [ ] Each lifecycle transition produces exactly one Plane transition action.
  - [ ] Redelivery produces none.

### CORE-32: Readiness → refiner → code-worker rules
- **Milestone:** M2
- **Blocked by:** CORE-29, CORE-30, CORE-31
- **Cross-desk needs:** agents: the story-readiness and refiner definitions, with typed results (`ready|not_ready`; `waiting` with the structured round, or `refined`)
- **Delivers:** the rules:
  - dispatch → readiness;
  - not ready → refiner;
  - a human Plane comment on a waiting item → refiner;
  - refined or ready → code-worker;
  - a refiner `waiting` result → one Plane comment rendered from the typed round (numbered questions with recommended answers).
- **Acceptance criteria:**
  - [ ] The flow test with fake Plane and the scripted harness runs: unready ticket → refiner round → item in Needs you → reply comment → refined → code-worker starts.
  - [ ] A comment by floatilla itself doesn't resume the refiner.
  - [ ] The rendered round comment matches a golden rendering of the typed round.

### CORE-33: Ledger: full lifecycle stage and status
- **Milestone:** M2
- **Blocked by:** CORE-18
- **Cross-desk needs:** cli: the work list and stage track consume these values
- **Delivers:**
  - the ledger derives the lifecycle stage track from the TUI brief (dispatched … done/reverted) and the status (running, needs you, stalled, failed, held, queued, done);
  - review cycle n/cap and time in stage are exposed through ListWorkItems.
- **Acceptance criteria:**
  - [ ] Fixture streams for each path (including the review ↔ amend loop and Needs you) produce the expected stage and status at every step.

### CORE-34: Stalled detection
- **Milestone:** M2
- **Blocked by:** CORE-22, CORE-33
- **Cross-desk needs:** none
- **Delivers:**
  - the ledger checks per-state time limits from config (agent without a heartbeat, Needs you too long, In review too long, cap reached);
  - it publishes `workitem.stalled`;
  - a rule retries once, then flags.
- **Acceptance criteria:**
  - [ ] Each state's limit fires exactly once under a fake clock.
  - [ ] The retry rule fires once, and a second stall flags instead.

### CORE-35: Needs-you data and AnswerPrompt
- **Milestone:** M2
- **Blocked by:** CORE-21, CORE-28, CORE-32
- **Cross-desk needs:** cli: the Needs-you inbox
- **Delivers:**
  - the ledger keeps the latest typed refiner round per work item, and the gateway exposes it to the Needs-you inbox;
  - `AnswerPrompt` takes answers per question (accept the recommendation or override), and posts them as one ordinary Plane comment on the work item, through a Plane action with `actor: human`. It is identical to replying in Plane.
- **Acceptance criteria:**
  - [ ] The inbox data returns the round's questions and recommended answers as structured fields.
  - [ ] Calling AnswerPrompt results in one comment action.
  - [ ] The resulting comment event resumes the refiner in the CORE-32 flow test.

### CORE-36: PR stage control I: stage model, adopt, hold, re-review, request amendments
- **Milestone:** M2
- **Blocked by:** CORE-21, CORE-22, CORE-33
- **Cross-desk needs:** cli: the PR stage menu (V5)
- **Delivers:** a gateway `PrAction` with the allowed transitions per stage, and refusal reasons for the rest. It covers:
  - adopt an existing PR (link to a ticket, choose the entry stage);
  - hold and unhold (the daemon honours holds);
  - request review / re-review;
  - request amendments with extra notes.

  Every action is an event with `actor: human`, tagged as an intervention.
- **Acceptance criteria:**
  - [ ] Each action produces the expected events and runs.
  - [ ] A disallowed transition is refused with its reason.
  - [ ] A held PR gets no rule-dispatched runs until it is unheld.

### CORE-37: PR stage control II: promote, enqueue override, close and revert
- **Milestone:** M2
- **Blocked by:** CORE-12, CORE-36
- **Cross-desk needs:** cli: confirmation flow for override and destructive actions
- **Delivers:**
  - new `source-github` verbs: ready_for_review, close, and revert (open a revert PR as `floatilla-merger` and enqueue it);
  - the corresponding PrActions: promote draft, approve and enqueue merge (override), close/abort (stops runs), revert.
- **Acceptance criteria:**
  - [ ] Each verb works against the fake API with the right App identity.
  - [ ] Close/abort stops active runs.
  - [ ] Every action is recorded as an intervention.

### CORE-38: GetWorkItem timeline and transcripts
- **Milestone:** M2
- **Blocked by:** CORE-21, CORE-33
- **Cross-desk needs:** cli: the work item detail view (V4); agents: the transcript format in the object store
- **Delivers:** GetWorkItem returns:
  - the ordered timeline of events;
  - runs with manifests;
  - review findings per cycle, including which ones the amender resolved;
  - transcript retrieval for a run.
- **Acceptance criteria:**
  - [ ] After the M1 flow fixture, the timeline, findings per cycle and a run's transcript are returned.

---

## M3: Local ↔ cloud (FLOAT-28)

### CORE-39: Checkpoint format and ledger parser
- **Milestone:** M3
- **Blocked by:** CORE-18, CORE-27
- **Cross-desk needs:** agents (floatilla-skills): `implement-ticket` writes checkpoints in this format
- **Delivers:**
  - the contract for a checkpoint comment: a machine-readable header with step, done, decisions, next and branch@SHA, plus a readable body;
  - a parser in the ledger that turns checkpoint comments into timeline entries.
- **Acceptance criteria:**
  - [ ] Round-trip tests pass (format → parse → same data).
  - [ ] A malformed checkpoint is kept as a plain comment, not dropped.

### CORE-40: Dispatch resumes from a checkpoint and branch
- **Milestone:** M3
- **Blocked by:** CORE-19, CORE-22
- **Cross-desk needs:** none
- **Delivers:**
  - the dispatch payload gains `resume_from` (checkpoint ID) and `branch`;
  - the daemon's code-worker rule carries them into the `RunRequest`, and the launcher into `RunInit`.
- **Acceptance criteria:**
  - [ ] A dispatch with `resume_from` yields a code-worker `RunInit` on the given branch, referencing the checkpoint.

### CORE-41: Context pack v2: ticket, checkpoints, links and run summaries
- **Milestone:** M3
- **Blocked by:** CORE-19, CORE-29, CORE-39
- **Cross-desk needs:** agents: the runner consumes the richer context pack
- **Delivers:** the ledger assembles the full context pack: ticket, checkpoints, linked PRs, and summaries of earlier runs.
- **Acceptance criteria:**
  - [ ] A resumed run's `RunInit` contains the latest checkpoint and all linked PRs.
  - [ ] The size limit is respected.

### CORE-42: Gateway Handoff
- **Milestone:** M3
- **Blocked by:** CORE-28, CORE-40, CORE-41
- **Cross-desk needs:** cli: `floatilla handoff` pushes the branch and drafts the checkpoint for editing
- **Delivers:** `Handoff` posts the handoff checkpoint as a Plane comment, then dispatches with `resume_from` and `branch`.
- **Acceptance criteria:**
  - [ ] Flow test: handoff → checkpoint comment action → code-worker `RunInit` contains the checkpoint and continues on the same branch.
  - [ ] The handed-off work then goes through the normal review → amend → merge rules.

---

## M4: Quality (FLOAT-29)

### CORE-43: source-schedule
- **Milestone:** M4
- **Blocked by:** CORE-04
- **Cross-desk needs:** none
- **Delivers:** cron-configured `src.schedule.tick` events with deterministic IDs, so a restart doesn't double-fire.
- **Acceptance criteria:**
  - [ ] Under a fake clock, each schedule fires once per slot, including across a restart.

### CORE-44: Archiver to local object storage
- **Milestone:** M4
- **Blocked by:** CORE-05
- **Cross-desk needs:** none
- **Delivers:**
  - the `archiver` copies SRC, AGENT, ACTIONS and transcripts to local object storage (MinIO in compose, or a mounted volume) as JSONL/Parquet;
  - it is resumable from its own cursor;
  - the ledger can be rebuilt from the archive.
- **Acceptance criteria:**
  - [ ] After a fixture run, the archive holds every event exactly once.
  - [ ] Restarting the archiver doesn't duplicate.
  - [ ] Rebuilding the ledger from the archive matches the live ledger.

### CORE-45: Lab isolation and the action recorder
- **Milestone:** M4
- **Blocked by:** CORE-12, CORE-28
- **Cross-desk needs:** agents: the backtest runner publishes lab runs and actions under `lab.`
- **Delivers:**
  - the launcher runs `lab.runs` with `env=lab`;
  - a recorder stores `lab.actions` as data;
  - sources never consume `lab.` and refuse any non-prod action.
- **Acceptance criteria:**
  - [ ] Lab actions are recorded and never reach the fake GitHub or Plane APIs.
  - [ ] A prod-subject action with `env=lab` is refused.

### CORE-46: Rules replay
- **Milestone:** M4
- **Blocked by:** CORE-10, CORE-44
- **Cross-desk needs:** none
- **Delivers:** a deterministic tool that runs archived events through a candidate rule set and lists every decision that differs from the baseline rule set.
- **Acceptance criteria:**
  - [ ] With a fixed archive and two rule versions, the report lists exactly the expected changed decisions.
  - [ ] Running it twice gives identical output.

### CORE-47: Backtest gate for rule changes
- **Milestone:** M4
- **Blocked by:** CORE-12, CORE-46
- **Cross-desk needs:** none (the agents desk owns the gate for agent definitions and prompts)
- **Delivers:**
  - a `source-github` verb `create_check_run`, so the local stack can post backtest results as PR checks (also used by the agents desk's backtest gate);
  - a check on PRs that change rules: the local stack runs a rules replay against the archive and posts pass or regress against configured tolerances as a check run.
- **Acceptance criteria:**
  - [ ] `create_check_run` posts a check on the fake API as the right App.
  - [ ] A PR that changes a rule's outcome on fixtures fails the check with the diff in its summary.
  - [ ] An unrelated PR skips the check.

### CORE-48: Read-only access to floatilla-rubrics for the local stack
- **Milestone:** M4
- **Blocked by:** CORE-57
- **Cross-desk needs:** none
- **Status:** **ready-for-human** (account-level: deploy key or read-only token on the human-only repo)
- **Delivers:** a read-only credential for the stack to check out `floatilla-rubrics`, stored outside every agent's reach.
- **Acceptance criteria:**
  - [ ] The stack can clone the rubrics repo read-only.
  - [ ] No agent definition or sidecar is configured with the credential.

### CORE-49: Rubrics mounted from floatilla-rubrics
- **Milestone:** M4
- **Blocked by:** CORE-30, CORE-48
- **Cross-desk needs:** agents: the scorers and judge read rubrics from what core mounts
- **Delivers:**
  - core checks out the rubrics repo and mounts it read-only for core and lab scorers;
  - it replaces the M2 stand-in config for the definition of ready (still passed in `RunInit` to readiness and refiner runs), while the scoring rubrics are never passed to any run;
  - it records the rubric version on scores;
  - the egress allow-lists block the repo for every agent kind.
- **Acceptance criteria:**
  - [ ] A rubric change updates the recorded rubric version.
  - [ ] An egress test shows sandboxes can't reach the rubrics repo.

### CORE-50: Ledger quality data and gateway scores API
- **Milestone:** M4
- **Blocked by:** CORE-18
- **Cross-desk needs:** agents: `lab.backtest.completed` and `divergence.detected` events with reports; cli: the scores view (V7)
- **Delivers:**
  - ledger tables for episodes, scores, labels and measurements, projected from the agents desk's events;
  - gateway `GetScores`, `ListBacktests` and `GetBacktest`.
- **Acceptance criteria:**
  - [ ] Fixture backtest and divergence events project into the tables.
  - [ ] The RPCs return the current score against the baseline, the history, and the regressed episodes with run links.

### CORE-51: Backtest and divergence triggers
- **Milestone:** M4
- **Blocked by:** CORE-43, CORE-50
- **Cross-desk needs:** agents: the backtest runner and calibrator as agent kinds or services
- **Delivers:**
  - the ledger publishes a run-count event every X runs per agent kind;
  - rules start divergence measurement at whichever comes first, X runs or N days, and the nightly backtests on schedule ticks.
- **Acceptance criteria:**
  - [ ] With a fake clock and run counter, the measurement fires at X runs or N days, whichever comes first, and only once.

### CORE-52: Labeller: outcome labels on past runs
- **Milestone:** M4
- **Blocked by:** CORE-37, CORE-50
- **Cross-desk needs:** none
- **Delivers:** the `labeller` attaches outcome labels from later events to the runs they concern:
  - reverts;
  - PRs closed unmerged;
  - tickets bounced back;
  - human interventions.
- **Acceptance criteria:**
  - [ ] A fixture revert labels the code-worker, reviewer and merge runs of the reverted PR.
  - [ ] An intervention labels the active run.
  - [ ] Replaying the fixtures twice gives the same labels.

---

## M5: Safety net (FLOAT-30)

### CORE-53: Kill switches enforced at the point of action
- **Milestone:** M5
- **Blocked by:** CORE-10, CORE-12, CORE-28
- **Cross-desk needs:** none
- **Delivers:** the daemon (before every dispatch) and the sources (before every action) read KV `control` on every decision, never from a cache. The switches are:
  - global pause;
  - per-repo merge `auto`/`off`;
  - per-repo maximum merges per hour;
  - per-agent-kind pause.

  Every change and refusal is an event.
- **Acceptance criteria:**
  - [ ] For each switch, the daemon refuses dispatch and the sources refuse actions on every path, with a reason (table-driven test).
  - [ ] Clearing a switch resumes immediately.

### CORE-54: Gateway control RPCs
- **Milestone:** M5
- **Blocked by:** CORE-21, CORE-53
- **Cross-desk needs:** cli: the kill switch view (V8) with confirmation
- **Delivers:** `GetControl` and `SetControl` (plus a list). They show automatic trips with their reason and time. Each change is logged as an event with `actor: human`.
- **Acceptance criteria:**
  - [ ] Setting and clearing each switch through the RPCs changes enforcement and emits events.
  - [ ] Trips appear with their reason.

### CORE-55: merge-watch with auto-revert
- **Milestone:** M5
- **Blocked by:** CORE-22, CORE-31, CORE-37
- **Cross-desk needs:** none
- **Delivers:** a rule triggered on merged:
  - it watches check suites on the merge commit and on main for a configured window;
  - on a regression it opens and enqueues a revert as `floatilla-merger`;
  - it then reopens the ticket in Plane with the failure attached.
- **Acceptance criteria:**
  - [ ] Flow test with fake GitHub: a failing check on main after a merge → revert PR → merged → ticket reopened with a comment.
  - [ ] A green window ends the watch with no action.

### CORE-56: Revert-rate fuse
- **Milestone:** M5
- **Blocked by:** CORE-53, CORE-55
- **Cross-desk needs:** none
- **Delivers:** the ledger computes the revert rate over the last N merges per repo. When it crosses the threshold, it trips the fuse: the repo's merge setting goes to `off` and a fuse-tripped event is published.
- **Acceptance criteria:**
  - [ ] A synthetic revert history crossing the threshold trips the fuse once, with an event.
  - [ ] Below the threshold nothing changes.

---

## Resolved by the ticket review

All seven open points were settled in `docs/specs/amendments-ticket-review.md`:
repo creation and all rulesets moved into CORE-57 (Account setup); publishing
uses GitHub Packages and git tags; `mint_token` uses request/reply on the
sidecar's run-scoped inbox; the definition of ready goes in `RunInit` and the
scoring rubrics stay hidden; `GetStackStatus` covers the TUI header; CORE-02
stays one ticket.

## Published

Published to Plane on 2026-12-13: 59 tickets, FLOAT-31 to FLOAT-89. Each one is in its milestone module, has its parent spec issue set, and has native `blocked_by` relations. Cross-desk needs remain description sections only; the agents and cli desks haven't published yet, so there is nothing to link to.

| Local ID | Plane | Milestone | Title |
| --- | --- | --- | --- |
| CORE-01 | FLOAT-31 | M0 | [core] Tag the POC and reset main to a v2 skeleton with CI |
| CORE-02 | FLOAT-32 | M0 | [core] v2 contract (protobuf) with golden fixtures and compatibility checks |
| CORE-03 | FLOAT-33 | M0 | [core] Publish the generated Go and TypeScript code |
| CORE-04 | FLOAT-34 | M0 | [core] Bus layout: streams, KV buckets, object store and subject grammar |
| CORE-05 | FLOAT-35 | M0 | [core] Local compose stack with an observability profile and smoke script |
| CORE-06 | FLOAT-36 | M0 | [core] Guide for the three GitHub Apps, rulesets and merge queue |
| CORE-08 | FLOAT-37 | M1 | [core] Bus-seam test harness: fake GitHub API, fixture replay and action recorder |
| CORE-57 | FLOAT-38 | M0 | [core] Account setup |
| CORE-09 | FLOAT-39 | M1 | [core] Daemon skeleton: typed rules dispatch runs exactly once |
| CORE-11 | FLOAT-40 | M1 | [core] source-github ingest by polling |
| CORE-10 | FLOAT-41 | M1 | [core] Daemon actions and loop guards |
| CORE-12 | FLOAT-42 | M1 | [core] source-github actions: comment, review, pull requests and enqueue_merge |
| CORE-13 | FLOAT-43 | M1 | [core] Agent definition registry |
| CORE-14 | FLOAT-44 | M1 | [core] Launcher: RUNS consumer starting sidecar + sandbox pairs |
| CORE-15 | FLOAT-45 | M1 | [core] Run-scoped NATS credentials for the sidecar |
| CORE-17 | FLOAT-46 | M1 | [core] Launcher watchdog and StopRun |
| CORE-16 | FLOAT-47 | M1 | [core] mint_token: scoped git credentials for the sidecar |
| CORE-18 | FLOAT-48 | M1 | [core] Ledger: Postgres projection of work items, runs and events |
| CORE-20 | FLOAT-49 | M1 | [core] Gateway: Dispatch and WatchEvents |
| CORE-19 | FLOAT-50 | M1 | [core] Context pack in RunInit (v1) |
| CORE-21 | FLOAT-51 | M1 | [core] Gateway: ListWorkItems, GetWorkItem and StopRun |
| CORE-22 | FLOAT-52 | M1 | [core] M1 rule set and per-work-item cost budget |
| CORE-23 | FLOAT-53 | M1 | [core] Observability: one trace per work item |
| CORE-58 | FLOAT-54 | M1 | [core] Smoke repo |
| CORE-59 | FLOAT-55 | M1 | [core] CI-fixer rules and rerun_failed_jobs |
| CORE-60 | FLOAT-56 | M1 | [core] Gateway GetStackStatus |
| CORE-61 | FLOAT-57 | M1 | [core] SearchTickets through a minimal source-plane |
| CORE-24 | FLOAT-58 | M1 | [core] End-to-end first-loop flow test in CI |
| CORE-27 | FLOAT-59 | M2 | [core] source-plane ingest |
| CORE-30 | FLOAT-60 | M2 | [core] Definition of ready in RunInit for readiness and refiner runs |
| CORE-26 | FLOAT-61 | M1 | [core] Smoke test trigger and live smoke rule |
| CORE-28 | FLOAT-62 | M2 | [core] source-plane actions: transition, comment, create_subissue and link |
| CORE-29 | FLOAT-63 | M2 | [core] Linker: one correlation per work item across Plane and GitHub |
| CORE-31 | FLOAT-64 | M2 | [core] Plane state write-back rules |
| CORE-33 | FLOAT-65 | M2 | [core] Ledger: full lifecycle stage and status |
| CORE-32 | FLOAT-66 | M2 | [core] Readiness → refiner → code-worker rules |
| CORE-34 | FLOAT-67 | M2 | [core] Stalled detection |
| CORE-35 | FLOAT-68 | M2 | [core] Needs-you data and AnswerPrompt |
| CORE-36 | FLOAT-69 | M2 | [core] PR stage control I: stage model, adopt, hold, re-review, request amendments |
| CORE-38 | FLOAT-70 | M2 | [core] GetWorkItem timeline and transcripts |
| CORE-39 | FLOAT-71 | M3 | [core] Checkpoint format and ledger parser |
| CORE-37 | FLOAT-72 | M2 | [core] PR stage control II: promote, enqueue override, close and revert |
| CORE-40 | FLOAT-73 | M3 | [core] Dispatch resumes from a checkpoint and branch |
| CORE-41 | FLOAT-74 | M3 | [core] Context pack v2: ticket, checkpoints, links and run summaries |
| CORE-42 | FLOAT-75 | M3 | [core] Gateway Handoff |
| CORE-43 | FLOAT-76 | M4 | [core] source-schedule |
| CORE-44 | FLOAT-77 | M4 | [core] Archiver to local object storage |
| CORE-45 | FLOAT-78 | M4 | [core] Lab isolation and the action recorder |
| CORE-46 | FLOAT-79 | M4 | [core] Rules replay |
| CORE-48 | FLOAT-80 | M4 | [core] Read-only access to floatilla-rubrics for the local stack |
| CORE-50 | FLOAT-81 | M4 | [core] Ledger quality data and gateway scores API |
| CORE-53 | FLOAT-82 | M5 | [core] Kill switches enforced at the point of action |
| CORE-55 | FLOAT-83 | M5 | [core] merge-watch with auto-revert |
| CORE-47 | FLOAT-84 | M4 | [core] Backtest gate for rule changes |
| CORE-49 | FLOAT-85 | M4 | [core] Rubrics mounted from floatilla-rubrics |
| CORE-51 | FLOAT-86 | M4 | [core] Backtest and divergence triggers |
| CORE-52 | FLOAT-87 | M4 | [core] Labeller: outcome labels on past runs |
| CORE-54 | FLOAT-88 | M5 | [core] Gateway control RPCs |
| CORE-56 | FLOAT-89 | M5 | [core] Revert-rate fuse |
