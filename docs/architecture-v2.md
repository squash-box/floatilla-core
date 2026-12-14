# Floatilla v2: event-driven core

Status: draft for review, 2026-12-12. Owner: conductor. Desks: core, agents, cli.

> **Superseded in part (2026-12-13).** The grilling rounds changed several
> decisions in this document:
> - Flows start from a dispatch, not from a Plane state.
> - A sidecar outside the sandbox replaces the in-sandbox Go supervisor.
> - The reviewer never amends.
> - The rubrics live in a separate repo.
> - v1 is local only, with polling.
>
> Where this document conflicts with `docs/adr/` or the specs in
> `docs/specs/` (also FLOAT-24…30 in Plane), those win.

## 1. Premise

Floatilla used to be a control plane that queued *tasks* and drove them through
stage-based workflows. Now it is an **event-driven** system:

* **Sources** turn what happens in external systems (GitHub, Plane) into
  normalised events on a bus.
* **Daemons** subscribe to those events and, by rule, either **launch an agent**
  or **perform an action**.
* **Agents** do the work in sandboxes and publish their results back onto the bus
  as events, which can trigger further rules.

There is no central workflow engine. Rules chained through events form the
workflow.

```
 Plane story → Todo ──▶ story-readiness agent ──ready──▶ code-worker agent ──▶ PR opened
 PR opened (not by bot) ──▶ reviewer agent ──▶ review posted
 PR approved by reviewer app ──▶ action: github.enqueue_merge ──▶ merge queue ──▶ merged ──▶ merge-watch
```

The whole stack runs on a single machine (docker compose), with the same images
and config shape as the cloud deployment.

## 2. Components

```
 GitHub ──webhook──▶ source-github ─┐                       ┌─▶ floatilla-daemon (cloud rules) ──▶ launcher ──▶ sandbox
 Plane  ──webhook──▶ source-plane  ─┤ src.*                 ├─▶ floatilla-daemon (local rules) ──▶ launcher ──▶ sandbox
                         ▲          ├──────▶ NATS JetStream ┤
                         │ actions.*│                       ├─▶ ledger ──▶ Postgres ◀──── gateway (Connect API) ◀── CLI/TUI
                         └──────────┘                       └─▶ gateway (live event stream) ─────────────────────────┘
```

| Component | Repo / desk | Role |
| --- | --- | --- |
| `source-github` | core | Receives webhooks and reconciles; publishes `src.github.*`; executes `actions.github.*`; mints scoped tokens |
| `source-plane` | core | Same for Plane: publishes `src.plane.*`, executes `actions.plane.*` |
| NATS JetStream | core | The bus |
| `floatilla-daemon` | core | Evaluates rules, then launches agents or emits actions. Idempotent, with concurrency caps and loop guards |
| `launcher` (service) + Docker runtime | core | Consumes the `RUNS` work queue, starts and stops sandbox containers with per-host concurrency, runs the watchdog |
| `ledger` | core | Projects every event into *work items* in Postgres |
| `gateway` | core | Connect API for the CLI/TUI: queries the ledger, streams events live, answers prompts, publishes handoffs |
| `source-schedule` | core | Publishes `src.schedule.tick` on cron, which drives backtests and housekeeping rules (§8.5) |
| `archiver` | core | Copies every stream to S3 (Parquet/JSONL) for permanent retention (§8.1) |
| `labeller` | core | Attaches delayed outcome labels to past runs from later events (§8.4) |
| `backtest-runner` | agents | Replays episodes against a candidate agent version in `lab` and scores them (§8.2) |
| `supervisor` + agent runtime | agents | Sandbox PID 1 plus the TS agent loop; publishes `agent.*` events |
| Agent definitions | agents | `code-worker`, `story-readiness`, `reviewer`, ... (prompt, tools, policy, image, result schema) |
| `floatilla` CLI/TUI | cli | Work lists, the live event flow, prompt answering, local handoff of spikes and part-done tasks |

### 2.1 Sources (one container per source)

Each source is a self-contained adapter and the **only** holder of that system's
credentials.

* **Ingress:** an HTTP webhook endpoint verifies signatures (GitHub HMAC, Plane
  secret), publishes to JetStream, and only *then* returns 2xx. Fork PRs are
  marked `untrusted` (§2.7).
* **Deterministic event IDs:** `id = hash(source, entity, entity revision or
  updated_at, change)`, so a webhook and the reconcile poll that sees the same
  change produce **the same ID**. Dedupe uses `Nats-Msg-Id` for the short window
  and the KV bucket `seen` (TTL of days) for late reconciles.
* **Reconcile:** a periodic poll compares the system's current state with the
  last one seen (cursor kept in a NATS KV bucket) and emits any events that were
  missed. Reconcile only sees the *latest* state: transitions in between that
  happened while the source was down (Todo → In Progress → Todo) are lost, and
  rules must tolerate this. If no public URL is available (some local setups),
  you can shorten the poll interval so it acts as polling mode, or use a tunnel
  (smee.io or cloudflared).
* **Ownership:** each deployment (local or cloud) has a list of **owned repos and
  Plane projects** in its config. Sources drop events for anything they don't
  own, and refuse actions on it. Two deployments never own the same entity, and
  they use separate GitHub Apps and webhooks, so a laptop stack and the cloud
  stack can't both act on one PR.
* **Linker:** sources fill in `correlation_id` by looking up the KV bucket
  `links`, which maps a subject to its work item. Links come from conventions
  (branch `PROJ-123/...`, PR title `[PROJ-123]`, or a Plane link to the PR) and
  are written when first seen. The relationship is many-to-many: one story can
  have several PRs, and one PR can close several stories. Without a link, the
  subject becomes its own correlation.
* **Normalise:** turns each payload into an `Event` envelope with a **typed
  payload** (§3).
* **Egress:** a durable consumer on `actions.<source>.>` runs each action and
  replies with `src.<source>.action.completed|failed`. Before running anything,
  the source checks that:
  1. `env == ENV_PROD`;
  2. the target is owned;
  3. the **requesting agent kind or rule is allowed to perform this action**
     (an action allow-list per agent kind, for example `reviewer`: comment and
     review; never merge or push);
  4. the kill switch is off (§2.7).
* **Rate limits:** a token bucket per GitHub installation and per Plane
  workspace is shared by reconcile, reads and actions. Actions back off on 429s
  and on GitHub's secondary rate limits.
* **Token minting (GitHub):** sandboxes still need git push access. When a run
  starts, the daemon requests `actions.github.mint_token`, scoped to the one repo
  with contents and pull-request permissions and short-lived (GitHub App
  installation token). The sandbox never holds the long-lived credential.

### 2.2 Bus: NATS JetStream

| Stream | Subjects | Retention | Purpose |
| --- | --- | --- | --- |
| `SRC` | `src.>` | limits (30d), replayable | Normalised source events |
| `AGENT` | `agent.>` | limits (30d) | Agent lifecycle and results |
| `ACTIONS` | `actions.>` | work-queue | Commands for sources |
| `RUNS` | `runs.<agent_kind>` | work-queue | `RunRequest`s from daemons to launchers (§2.3) |
| `LOG` | `log.>` | limits (short, e.g. 3d) | Agent log lines for the TUI |
| `DLQ` | `dlq.>` | limits (30d) | Events that failed rule evaluation or retries too many times |
| KV `cursors` | | | Source reconcile cursors |
| KV `seen` | | TTL (days) | Source event-ID dedupe across webhook and reconcile |
| KV `keys` | | TTL per state | Daemon idempotency keys and their state (§2.3) |
| KV `links` | | | Subject → correlation (the linker) |
| KV `runs` | | | Live runs and their last heartbeat (watchdog) |
| KV `control` | | | Kill switches and per-repo autonomy settings (§2.7) |

Every stream has both an age limit and a size limit.

Subject grammar: `src.<source>.<entity>.<verb>`, `agent.<kind>.<verb>`,
`actions.<source>.<verb>`, `log.<run_id>`. Backtest and lab traffic lives under
its own `lab.` prefix (for example `lab.agent.reviewer.completed` and
`lab.actions.github.merge`), and no source consumes from it (§8.3).

Examples:
- `src.plane.issue.state_changed`
- `src.github.pull_request.opened`
- `src.github.pull_request_review.submitted`
- `src.local.handoff`
- `agent.code-worker.completed`
- `actions.github.merge`

### 2.3 Daemon

There is one binary, `floatilla-daemon`, and each instance loads a rule set and
owns a durable consumer group. Run several instances for HA (they share the
consumer), or partition them by rule set (for example cloud vs. a developer's
local daemon that only takes `src.local.handoff` where `owner == me`).

**The daemon decides; launchers execute.** For a `run:` rule, the daemon
publishes a `RunRequest` to `runs.<agent_kind>` and acks the trigger right away.
Launchers (one or more per Docker host) consume `RUNS` with their own
concurrency caps, so a burst (200 stories moved to Todo) queues up in a stream
instead of piling up as unacked triggers and redelivery storms. This settles the
launcher-placement question: the launcher is a separate service.

Rule shape (YAML):

```yaml
rules:
  - id: story-ready-check
    on: src.plane.issue.state_changed
    when: event.payload.to_state == "Todo"
    key: "{{event.subject}}:readiness"            # idempotency key
    run: { agent: story-readiness }

  - id: start-coding
    on: agent.story-readiness.completed
    when: event.payload.result.verdict == "ready"
    key: "{{event.subject}}:code"
    run: { agent: code-worker, concurrency: 4 }

  - id: review-pr
    on: [src.github.pull_request.opened, src.github.pull_request.synchronize]
    when: "!event.payload.untrusted"               # no fork PRs (§2.7)
    key: "{{event.subject}}:{{event.payload.head_sha}}:review"
    limits: { per_correlation: 5 }                  # max 5 review cycles per work item
    run: { agent: reviewer }                        # reviews agent-written PRs too

  - id: fix-review
    on: src.github.pull_request_review.submitted
    when: event.payload.state == "changes_requested" && event.payload.reviewer_role == "reviewer"
    key: "{{event.subject}}:{{event.payload.review_id}}:fix"
    limits: { per_correlation: 4 }
    run: { agent: code-worker, args: { mode: address_review } }

  - id: merge-approved
    on: src.github.pull_request_review.submitted
    when: event.payload.state == "approved" && event.payload.reviewer_role == "reviewer"
    key: "{{event.subject}}:{{event.payload.head_sha}}:merge"
    do: { action: github.enqueue_merge, args: { expected_head_sha: "{{event.payload.head_sha}}" } }
```

* `when` uses CEL (cel-go), **type-checked against the payload protos when the
  rules load**. A rule that references a missing field fails at startup, not
  silently at runtime. An evaluation error at runtime sends the event to
  `dlq.rules` and increments a metric.
* `run` publishes a `RunRequest` with the triggering event as its input. `do`
  publishes an action. A rule has one or the other.
* **Idempotency keys have states:** in the KV bucket `keys`, a key moves from
  `claimed` (short TTL) to `dispatched` to `done`/`failed`. Claiming uses a KV
  create-if-absent. If the daemon crashes after claiming, the `claimed` TTL
  expires and the redelivered event is processed again, so no work is lost
  silently. A `done` key blocks duplicates.
* **Keys include an epoch.** A key template should include the entity revision
  (`head_sha`, the issue's `updated_at` or state-change ID), so a *legitimate*
  re-trigger (a story moved back to Todo after a bounce) gets a new key and runs
  again. Keys used only to absorb duplicate deliveries rely on TTL instead.
* **Loop guard (based on where events came from, not who made them):**
  - Every event carries `hop`: a source event from a human is 0, and each
    rule-caused step adds 1.
  - The daemon refuses to act at `hop > max_hops` (default 12) and publishes
    `dlq.loop`.
  - `limits.per_correlation` caps how often a rule may fire for one work item,
    which stops the review → fix → review cycle.
  - A per-correlation **cost budget** (from the ledger's run costs) stops a
    runaway chain.
  - Bot-authored events are processed normally. That's how agent-written PRs
    get reviewed.
* **Ordering per work item:** the daemon holds a short lease per `subject` in KV
  while it evaluates and dispatches, so two events for the same PR are never
  decided at the same time. If scale needs it later, subject partitioning
  replaces the lease.
* **Correlation:** the daemon copies `correlation_id` onto everything it causes
  (runs, actions, agent results), adds 1 to `hop`, and sets `causation_id`.
* **Versioned rules:** every decision records `rule_id` and `rule_version` (the
  git SHA of the rules file), and the run manifest carries them.
* The daemon acks the trigger only after the `RunRequest` or action has been
  published (JetStream publish ack).

### 2.4 Agents

The sandbox model is unchanged: the launcher's Docker runtime starts one
container per run, the supervisor is PID 1 and drives the TS agent loop over
stdio. What changes:

* **Input:** `RunInit` carries the triggering `Event` plus the agent definition,
  instead of a Task, Workflow and Stage.
* **Output:** the supervisor publishes `agent.<kind>.started`, `needs_input`,
  `progress`, `completed` and `failed`, plus `log.<run_id>`. `completed` carries
  a **typed result** declared by the agent definition (for example
  `story-readiness` → `{verdict: ready|not_ready, reasons[]}`). Rules match on
  that result.
* **Side effects:** an agent asks for external writes (comment, move card) by
  emitting actions through the supervisor, and the supervisor enforces the
  agent's policy. Git push uses the minted scoped token.
* **Agent definitions** replace stage-based packs. Each holds: kind, image,
  prompt template, tools, permission policy, model config, result schema,
  timeout and budget.
* **Parking goes away.** A run is one piece of work. "Wait for review" is no
  longer a parked stage. It's a different rule firing later on a later event.
* **Questions end the run.** When an agent needs input, it asks in the source
  (a PR comment or a Plane comment, through an action). It then pushes work in
  progress and completes with result `{status: waiting, question_ref}`. The
  reply comment is a source event, and a rule starts a new run with the reply.
  No container sits idle waiting. `AnswerPrompt` in the TUI posts the same
  comment, so the source thread is the single place the conversation lives.
* **Continuity across runs:** `RunInit` includes a **context pack** for the
  correlation: summaries and results of earlier runs plus the linked story and
  PR, read from the ledger. Agents must push their branch before completing, so
  the next run continues from git and not from a volume.
* **Watchdog:** the supervisor sends a heartbeat every 15 s into KV `runs`, and
  launchers update container state there. A sweep in the launcher service
  publishes `agent.<kind>.failed{reason: lost|timeout}` for runs with a stale
  heartbeat, a dead container, or a run past its timeout. Rules can retry on
  `failed` (within their limits), so a chain never stalls silently.
* **Untrusted input:** event text (PR and issue bodies, comments, diffs) goes
  into prompts as clearly marked data, never as instructions. An agent's
  allowed tools and actions come from its definition, and the source enforces
  them as well (§2.1), so a successful prompt injection can't widen what the
  agent is able to do.
* **Redaction:** the supervisor removes secrets (tokens, `.env` values, values
  that look like keys) from transcripts, logs and results before they leave
  the sandbox.

### 2.5 Ledger and gateway

* **The ledger** consumes `src.>`, `agent.>` and `actions.>`, and folds them by
  `correlation_id` into `work_items` (a story or PR thread), `runs` and an
  `events` index in Postgres. It is a pure projection, so it can be rebuilt by
  replaying the streams.
* **The gateway** is the Connect API that the CLI talks to:
  - `ListWorkItems` and `GetWorkItem` read the ledger.
  - `WatchEvents` streams bus subjects live.
  - `AnswerPrompt` publishes to `cmd.<run_id>`.
  - `StopRun`.
  - `Handoff` publishes `src.local.handoff`.

  The CLI never connects to NATS directly, which keeps auth in one place.

### 2.6 CLI handoff

`floatilla handoff --kind spike|task [--branch X]` pushes the local branch and
publishes `src.local.handoff` with the following:
- repo, branch and base;
- a summary (written by the user or generated by an LLM from the diff and
  notes);
- the target agent kind;
- an optional link to a story.

A rule (cloud or local daemon) picks it up.

### 2.7 Autonomous merge: identity, safety and recovery

Merging is **fully autonomous**: no human approves anything. Safety comes from
separate identities, independent review, mechanical checks, the ability to
undo, and kill switches, not from a person approving.

**Identities.** Each role is a separate GitHub App:

| App | Can | Cannot |
| --- | --- | --- |
| `floatilla-coder` | Push branches, open and update PRs, comment | Approve or merge |
| `floatilla-reviewer` | Submit reviews (approve or request changes), comment | Push or merge |
| `floatilla-merger` (held only by `source-github`) | Enqueue merges and create reverts | Be used from inside any sandbox |

Separate identities mean GitHub's own rule (authors can't approve their own PR)
holds, and branch protection can require an approval *from the reviewer app*.
The event's `reviewer_role` comes from which app submitted the review, so only
an approval from `floatilla-reviewer` triggers a merge.
⚠ This must be verified in an M1 spike: confirm that a GitHub App's approving
review counts toward required reviews under branch protection or rulesets.
Otherwise, branch protection requires the reviewer's status check instead.

**Merge path.**
1. The reviewer approves at `head_sha`.
2. `github.enqueue_merge` adds the PR to GitHub's **merge queue** (or, if the
   repo has no queue, auto-merge), pinned with `expected_head_sha`. If anything
   is pushed after the approval, the merge is refused.
3. The merge queue re-runs the required checks against the latest main, so two
   PRs that are each green can't break main together.
4. Branch protection is the backstop: required checks, the required reviewer,
   no direct pushes to main.

**Independent review.**
- The reviewer sees the story, the diff and the CI results, never the coder's
  transcript or reasoning.
- The reviewer can use a different model or provider from the coder (set in
  the agent definition).
- **Risk tiers:** a PR touching high-risk paths requires a second, independent
  reviewer pass before the merge rule fires. High-risk paths are set per repo in
  `.floatilla/risk.yaml`, for example migrations, auth, infra, CI config or
  dependency manifests. It's still autonomous, just a stricter bar.

**Post-merge watch and auto-revert.**
- After a merge, a `merge-watch` rule follows main's CI, plus any configured
  health signals (deploy status, error-rate webhooks), for a set window.
- On a regression it opens a revert PR (`floatilla-merger`) that skips the
  queue's review requirement but still has to pass the required checks, then
  merges it.
- It then reopens the story with the failure attached. The revert event goes
  into the ledger and the calibration labels (§8.4).

**Kill switches and autonomy levels** (KV `control`, set from the TUI or CLI,
checked by sources before every action and by daemons before every dispatch):
- `global.pause`: no new runs and no actions.
- `repo.<r>.merge`: `auto` | `off`. With `off`, the merge rule finishes at
  "approved" and the PR stays open.
- `repo.<r>.max_merges_per_hour`: a rate fuse. Hitting it pauses merges for the
  repo and raises an alert.
- An automatic trip: if the revert rate over N merges goes above a threshold,
  `repo.<r>.merge` is set to `off` and an alert is raised.

**Untrusted PRs.** PRs from forks or from accounts that aren't org members are
marked `untrusted` by `source-github`. The default rules never run agents with
tokens on them.

## 3. Contract: the `Event` envelope (`floatilla/v2/event.proto`)

```proto
message Event {
  string id = 1;              // deterministic: hash(source, entity, revision, change) (§2.1); also Nats-Msg-Id
  string source = 2;          // github | plane | local | floatilla
  string type = 3;            // pull_request.opened, issue.state_changed, code-worker.completed
  string subject = 4;         // stable entity ref: "github:owner/repo#42", "plane:PROJ-123"
  string correlation_id = 5;  // work-item thread; defaults to subject for source events
  string causation_id = 6;    // id of the event that caused this one
  Actor actor = 7;            // {kind: human|bot|floatilla, login}
  google.protobuf.Timestamp occurred_at = 8;
  oneof payload {             // typed, one message per event type; CEL type-checks against these
    PullRequestOpened pull_request_opened = 20;
    PullRequestReviewSubmitted pull_request_review_submitted = 21;
    IssueStateChanged issue_state_changed = 22;
    AgentCompleted agent_completed = 23;
    // ...
  }
  bytes raw = 10;             // original payload (optional, for debugging)
  string traceparent = 11;    // W3C trace context; correlation_id = trace, causation_id = parent span (§8.1)
  Env env = 12;               // ENV_PROD | ENV_LAB | ENV_SHADOW; sources execute actions only for ENV_PROD (§8.3)
  string agent_version = 13;  // set on agent.* events: agent definition git SHA + prompt hash + model id
  uint32 hop = 14;            // 0 for a source event from a human; +1 per rule-caused step (loop guard, §2.3)
  string rule_id = 15;        // the rule that caused this event, if any
  string rule_version = 16;   // git SHA of the rules file
  string deployment = 17;     // which deployment owns/emitted it (§2.1 ownership)
}
```

Per-type payload messages live next to the envelope, so CEL rules and agents can
rely on field names. Fields from GitHub or Plane that floatilla hasn't modelled
yet stay available in `raw` for debugging, but rules can't use them until
they're added to a typed payload. **core owns this proto, and changes to it are the
coordination point between desks.**

## 4. Deployment

* **Local:** `docker compose up` runs nats, postgres, source-github,
  source-plane, daemon, ledger and gateway. Sandboxes go through the host Docker
  socket. Webhooks come in through a tunnel, or reconcile runs at a short
  interval. Add `--profile observability` to also start
  `grafana/otel-lgtm` (§8.1).
* **Cloud:** the same images on a container host (Fly, ECS or k8s), with a
  public HTTPS ingress for the source webhooks. A developer's local daemon can
  join the cloud NATS through a leaf node or user creds, with subject
  permissions limited to its own handoff events.
* **Ownership:** each deployment declares the repos and Plane projects it owns
  and has its own GitHub Apps and webhooks (§2.1). A local stack used for
  development owns sandbox repos or projects, never the ones the cloud owns.
* **Config:** sources, rules and agent definitions are plain files mounted into
  the containers. Secrets come only from env or a secret store.

## 5. Repo split

| Repo | Contents |
| --- | --- |
| `floatilla-core` | `proto/` (source of truth, published via buf), `cmd/{source-github,source-plane,floatilla-daemon,floatilla-ledger,floatilla-gateway}`, `internal/{bus,rules,launcher,ledger,sources/*}`, `deploy/` |
| `floatilla-agents` | `internal/supervisor`, `runtime/agent`, `agents/<kind>/` definitions, sandbox image(s) |
| `floatilla-cli` | `cmd/floatilla`, `internal/tui`, `fleet-handoff/` design, handoff command |

The generated Go and TS code is consumed from core's buf module, or from a
tagged `gen` module.

### Fate of the current code

| Fate | Code |
| --- | --- |
| **Keep (core)** | `internal/bus` (new streams), `internal/launcher` (Runtime and Docker), the Plane client from `internal/tracker` → `sources/plane`, `deploy/` |
| **Move (agents)** | `internal/supervisor`, `runtime/agent` |
| **Move (cli)** | `cmd/floatilla`, `internal/tui`, `fleet-handoff/` |
| **Retire** | `internal/fsm`, `internal/control` (dispatcher, outbox relay, lease reaper), `internal/store` task model, `internal/packs` and `packs/dev` (replaced by rules plus agent definitions), the v1 `Task`/`Run`/`FleetService` protos |

## 6. Delivery plan

**M0: contract (core, reviewed by all desks).** `floatilla/v2` protos: the
`Event` envelope, per-type payloads, the agent result and lifecycle events, the
action request/result, the gateway service, and the observability fields
(`traceparent`, `env`, `agent_version`, the `RunManifest` message), the
loop-guard and provenance fields (`hop`, `rule_id`, `rule_version`,
`deployment`), typed payloads, deterministic IDs, the `RunRequest`, the
`waiting` result and the context pack. Stream, KV and subject layout in
`internal/bus`, including `RUNS`, `DLQ` and the `lab.` namespace. This is the
only serial step. After it, the desks work in parallel.

**M1: walking skeleton (one flow end to end, local).**
- core: source-github (webhook ingest plus dedupe, ownership, the action
  allow-list per agent kind, rate limits), daemon with type-checked CEL rules,
  key states, hop and per-correlation limits, and the `run`/`do` outcomes; the
  launcher service consuming `RUNS` with the watchdog; actions consumer for
  `github.enqueue_merge` and `comment` with **record mode**; kill switches;
  the three GitHub Apps, plus the **spike on whether app approvals count under
  branch protection**; OTLP traces, metrics and logs from every service, and
  compose, including the `observability` profile (`grafana/otel-lgtm`, §8.1).
- agents: the supervisor speaks v2 (Event in, `agent.*` out); it writes a **run
  manifest and full transcript** for every run, and its tool layer can record
  and replay. A `reviewer` agent definition, with versioning.
- cli: TUI event-flow view over `gateway.WatchEvents`.
- Target flow: *PR opened → reviewer requests changes → coder fixes → reviewer
  approves → merge queue → merged*, autonomously. The flow must
  show up as one trace, and every run must have a manifest and transcript.

**M2: Plane flow and archive.**
- core: source-plane, the linker, the ledger (plus context packs), the archiver,
  source-schedule, and the post-merge watch and auto-revert.
- agents: `story-readiness` and `code-worker` with typed results; the episode
  builder and backtest runner, with deterministic scorers.
- cli: a work-items list from the ledger, and a trace view for a work item.
- Target flow: *story → Todo → readiness → code → PR.* A nightly backtest of
  `reviewer` runs from a rule.

**M3: handoff, hybrid and calibration.**
- core: the gateway `Handoff` RPC, a local daemon joining a cloud bus, scoped
  token minting, prompt answering through the gateway, the labeller, and shadow
  mode in the daemon.
- agents: versioned rubrics plus an LLM judge, candidate-vs-baseline reports and
  promotion gates.
- cli: the `floatilla handoff` command, backtest report and trend views, and a
  labelling screen for human spot-checks.

**M4: cloud hardening.**
- Auth on the gateway and leaf nodes, and lab isolation through a separate NATS
  account.
- Dashboards and alerts (rule failures, cost, drift between the rubric and real
  outcomes).
- Replay tooling and DLQ handling.

## 7. Open questions

1. **Ledger in Postgres or NATS KV only?** Postgres is proposed because of the
   queryable work lists. KV would remove a dependency for minimal local setups.
2. ~~**Launcher placement**~~ **Decided:** a separate launcher service that
   consumes the `RUNS` work queue (§2.3).
3. ~~**Human-in-the-loop**~~ **Decided:** questions go to the source as
   comments, the run ends with `waiting`, and the reply event starts a new run
   (§2.4). Merging is fully autonomous (§2.7).
4. **Agent result → source writes:** should the daemon also post standard writes
   (for example, a readiness verdict as a Plane comment) as rule `do:`
   follow-ups, keeping agents free of side effects?
5. **Plane webhooks:** confirm self-hosted vs. cloud Plane and the webhook event
   coverage (state changes, comments).
6. **Episode fidelity:** how far should the supervisor record and replay tool
   I/O? Options: everything external (GitHub API, web fetches) or only
   non-deterministic calls. Repo state is always rebuilt from the commit SHA.
7. **Rubric ownership:** who signs off changes to the definition of good? A
   rubric change resets the baseline, so it should probably need human review,
   as a PR in floatilla-agents.
8. **Risk tiers:** what is the default high-risk path list, and what does a
   high-risk PR need: a second reviewer pass on a different model, or an extra
   check such as a full test-suite run?
9. **Post-merge health signals:** main CI is enough to start. Which deploy and
   error-rate signals should `merge-watch` consume, and from which source?
10. **Repos without a merge queue:** fall back to auto-merge plus
    `expected_head_sha` (strict status checks: "require branches to be up to
    date"), or refuse autonomy until a queue is enabled?

## 8. Observability and backtesting

Goals:
- **Observability:** every run can be explained after the fact (what it saw,
  what it did, why, and what it cost) and reproduced.
- **Backtesting:** agents are re-run on a schedule against recorded history, so
  we know they still meet our definition of good.
- **Calibration:** that definition of good is itself checked against real
  outcomes, so we know it's still accurate.

### 8.1 Telemetry

| Signal | Design |
| --- | --- |
| **Traces** | OpenTelemetry across every service and the supervisor. `Event.traceparent` carries the context over the bus. `correlation_id` is the trace, and `causation_id` is the parent span. One work item (Plane webhook → rule → readiness run → code run → PR → review → merge) is one trace. |
| **Run manifest** | The supervisor writes a `RunManifest` for every run: run ID, input event ID, rule ID, `agent_version` (definition git SHA plus prompt hash), model ID and settings, sandbox image digest, repo and commit SHA, `env`, start and end, outcome, tokens and cost. The ledger indexes it. |
| **Transcript** | Every model turn, tool call and tool result, in order. The supervisor already sees every tool call (it enforces the permission policy), so it records them there. Stored in NATS Object Store (local) or S3 (cloud), keyed by run ID and referenced from the manifest. |
| **Metrics** | Pushed over OTLP (never scraped, because sandboxes are short-lived) to the collector, then to Prometheus. Labelled by rule, agent kind and `agent_version`: how often each rule fires and with what outcome, run duration, cost, retries, `needs_input` rate, action success or failure, and dedupe hits. |
| **Logs** | Structured JSON with `trace_id`, `run_id` and `correlation_id` on every line, also shipped over OTLP (to Loki). |
| **Archive** | `archiver` copies `src.>`, `agent.>`, `actions.>` and the transcripts to S3 (Parquet/JSONL) permanently. JetStream keeps 30 days hot. Backtest datasets and ledger rebuilds read from the archive. |

**Pipeline.** Every service and the supervisor (including inside sandboxes)
export OTLP (traces, metrics and logs) to `OTEL_EXPORTER_OTLP_ENDPOINT`. Only
the endpoint changes between local and cloud.

**Local stack: `grafana/otel-lgtm`.** This is one container (about 1 GB of
RAM) holding an OTel collector, Prometheus, Tempo (traces), Loki (logs) and
Grafana. It sits behind a compose profile, so it's opt-in:

```sh
docker compose up                              # core stack; OTLP export fails quietly (no-op)
docker compose --profile observability up      # + otel-lgtm; Grafana on :3000, OTLP on :4317/:4318
```

Floatilla's Grafana dashboards (rules, runs by agent version, cost, action
failures, bus lag) are kept as JSON in `deploy/grafana/` and provisioned into
the container.

**Cloud:** the same OTLP export, pointed at a managed backend (Grafana Cloud,
or self-hosted Mimir/Tempo/Loki) through a collector. No code changes.

**What doesn't depend on the observability stack:**
- No code path requires it to be running.
- The TUI, backtests and calibration read run outcomes, cost, duration and
  `agent_version` from the **ledger** (run manifests), not from Prometheus.
- The ledger is the source of truth for agent data. The observability stack
  covers operations: rule fire rates, queue lag, error rates and traces.

### 8.2 Loop A: regression ("does the agent still meet our definition of good?")

1. **Episodes.** An episode is the input event, a repo snapshot (commit SHA),
   the recorded tool I/O and the expected outcome. The episode builder takes
   episodes from the archive and ledger (one per run, grouped by
   `correlation_id`). Curated **golden suites** per agent kind are versioned in
   floatilla-agents, for example `reviewer-golden` and `readiness-golden`.
2. **Replay.** `backtest-runner` runs each episode against a *candidate*
   `agent_version` in `env=lab`. Each episode runs N samples, because models
   aren't deterministic. The supervisor serves recorded tool responses where
   configured (open question 6), and pushes go to a throwaway remote.
3. **Scoring:**
   - Deterministic checks: tests pass, diff applies, verdict matches the label,
     the review flags the known defect.
   - An LLM judge against a **versioned rubric**, which is the definition of
     good written down for each agent kind.
   - Cost and latency budgets.
4. **Report and gate.** The runner compares candidate and baseline per episode
   and in aggregate (pass rate with spread, cost, duration), and publishes
   `lab.backtest.completed` with the report. Promoting a new prompt, model or
   definition requires no regressions beyond the configured tolerance.

### 8.3 Isolation: `env` and the `lab.` namespace

- `env=lab` and `env=shadow` runs publish under `lab.`. Sources consume only
  `actions.>`, never `lab.actions.>`. Instead, a **recorder** stores lab and
  shadow actions as data, so they can be scored ("would have merged",
  "would have commented X").
- Sources also refuse any action whose envelope `env` isn't `ENV_PROD`, as a
  second safeguard.
- In the cloud, lab gets its own NATS account, with no export of `actions.>`
  into it (M4).

### 8.4 Loop B: calibration ("is our definition of good still accurate?")

Later events supply real outcome labels. `labeller` watches for them and
attaches labels to past runs in the ledger:

| Agent | Positive signal | Negative signal |
| --- | --- | --- |
| `story-readiness` | Story proceeds to merge without going back to refinement | Verdict was `ready`, but the story moved back to Backlog/Refinement within N days |
| `code-worker` | PR merged with few human commits and few review rounds; CI green | PR closed unmerged, heavily rewritten, or reverted |
| `reviewer` | No revert or fix-forward touching the reviewed lines within N days | Approved PR reverted, or main CI broken by it |
| `merge` action | — | Revert or hotfix tied to the merged PR |

On a schedule, calibration compares the rubric's scores with these outcome
labels and with human spot-check labels (from the TUI labelling screen). It
reports agreement for each agent kind. If agreement drops below a threshold,
it raises an alert to revise the rubric. A rubric change creates a new rubric
version and resets the baselines.

### 8.5 Shadow mode and scheduling

- **Shadow:** a rule can name a candidate next to the live agent:
  ```yaml
  run: { agent: reviewer, shadow: reviewer@candidate }
  ```
  The daemon launches both on the same live event. The shadow run gets
  `env=shadow`, and its actions are recorded and never executed. Shadow and live
  results are paired by `causation_id`, which gives a backtest on today's
  traffic before promotion.
- **Scheduling:** backtests and calibration are ordinary rules on
  `src.schedule.tick`:
  ```yaml
  - id: nightly-reviewer-backtest
    on: src.schedule.tick
    when: event.payload.schedule == "nightly"
    run: { agent: backtest-runner, args: { suite: reviewer-golden, candidate: "reviewer@main" } }
  - id: weekly-calibration
    on: src.schedule.tick
    when: event.payload.schedule == "weekly"
    run: { agent: calibrator, args: { window: 30d } }
  ```

### 8.6 Ownership

| Piece | Desk | Milestone |
| --- | --- | --- |
| `traceparent`, `env`, `agent_version` and `RunManifest` in the contract | core | M0 |
| OTLP export in all services, action record mode, `lab.` namespace, `observability` compose profile (`otel-lgtm`) and base dashboards | core | M1 |
| Run manifest, transcripts, tool record and replay in the supervisor; versioned agent definitions | agents | M1 |
| Archiver, source-schedule | core | M2 |
| Episode builder, backtest runner, deterministic scorers | agents | M2 |
| Trace view of a work item in the TUI | cli | M2 |
| Labeller, shadow mode | core | M3 |
| Versioned rubrics, LLM judge, promotion gates, calibrator | agents | M3 |
| Backtest reports and trends, labelling screen | cli | M3 |
| Lab NATS account, dashboards and drift alerts | core | M4 |
