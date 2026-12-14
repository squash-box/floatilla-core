# The v2 contract

The contract is the protobuf package `floatilla.v2` in `proto/floatilla/v2/`.
Every message that crosses a desk boundary (core, agents, cli) is defined
here. Core owns it, and changes to it are the coordination point between the
desks.

## Files

The spec's six modules map to files in one package, so consumers have one Go
import and one TypeScript directory:

| Module | Files | What |
| --- | --- | --- |
| event | `event.proto`, `common.proto`, `options.proto` | The `Event` envelope and every event payload |
| run | `run.proto`, `result.proto` | `RunRequest`, `RunInit` (context pack, definition of ready), `RunManifest`, `TranscriptEntry`, the typed results per agent kind |
| action | `action.proto` | `ActionRequest` / `ActionResult`, the action argument types, `mint_token` request/reply |
| agentdef | `agentdef.proto` | The agent definition file schema |
| gateway | `gateway.proto` | `GatewayService`, the Connect API for the CLI and TUI |
| control | `control.proto` | Kill switches and autonomy settings (KV `control`) |

The typed results live in `result.proto`, not `run.proto`, because protobuf
forbids import cycles: `run.proto` needs `Event`, and `Event` carries the
results.

## Generated code

- **Go:** the module `github.com/squash-box/floatilla-core/gen/go` (its own
  module, ADR-0014), package `floatillav2`, plus the Connect client and
  handler in `floatillav2connect`. Tags are `gen/go/v0.x.y`.
- **TypeScript:** published to GitHub Packages (FLOAT-33).
- `make generate` clears `gen/go/floatilla` and runs `buf generate`, so the
  output of a removed or renamed `.proto` file goes too. The hand-written
  `gen/go/eventid` and `gen/go/go.mod` are outside it. CI fails if `gen/go`
  doesn't match `proto/`, orphaned files included.

## Subject grammar

Every event payload type, every action argument type and `RunRequest`
declares the NATS subject it is published on, with the message option
`(floatilla.v2.bus_subject)`. A test fails if one is missing, doesn't match
the grammar, or repeats another type's subject.

| Stream | Subject | Example |
| --- | --- | --- |
| `SRC` | `src.<source>.<entity>.<verb>` | `src.github.pull_request.opened` |
| `AGENT` | `agent.<agent_kind>.<verb>` | `agent.reviewer.completed` |
| `ACTIONS` | `actions.<source>.<verb>` | `actions.github.enqueue_merge` |
| `RUNS` | `runs.<agent_kind>` | `runs.code-worker` |
| `LOG` | `log.<run_id>` | `log.run-1a2b3c` |
| `DLQ` | `dlq.<reason>` | `dlq.rules`, `dlq.loop` |

- `<source>` is `github`, `plane`, `cli`, `schedule` or `floatilla` (events
  floatilla raises itself, such as `work_item.stalled`). `Event.source` can
  also be `agent`, for the events on `agent.<agent_kind>.<verb>`.
- `src.floatilla.divergence.detected` is published with `env = PROD`, and
  only by the calibrator service.
- `<agent_kind>` is a subject token, so an agent kind must match
  `^[a-z][a-z0-9-]*$` (for example `code-worker`, `ci-fixer`,
  `story-readiness`). A test checks every kind in the fixtures.
- Templates use `{agent_kind}` and `{source}` placeholders. An action outcome
  is published by the source that executed it: `src.{source}.action.completed`.
- Lab and shadow traffic gets a `lab.` prefix, for example
  `lab.agent.reviewer.completed`. Templates never include it. Sources never
  consume `lab.`.
- `Event.type` is the payload's subject with placeholders filled and the
  stream prefix dropped: `src.<source>.` on SRC (`pull_request.opened`,
  `action.completed`), `agent.` on AGENT (`reviewer.completed`). A test
  checks every fixture's type against its payload's subject, and its source
  against the subject's `<source>`.
- `mint_token` is request/reply on the sidecar's run-scoped inbox and is
  never published to a stream, so it has no bus subject.

## Event IDs

`Event.id`, `ActionRequest.action_id` and `RunRequest.run_id` are
deterministic, so the same change seen twice (webhook and reconcile, or a
redelivery) gets the same ID. The ID is also the `Nats-Msg-Id`.

**Algorithm (v1).** Over the four fields `source`, `entity`, `revision` and
`change`:

```
input = "floatilla.event-id.v1" || 0x00
for each field in (source, entity, revision, change):
    input ||= uint32_be(byte length of UTF-8 field) || UTF-8 field
id = lowercase hex of the first 16 bytes of SHA-256(input)   (32 characters)
```

- `source` and `change` must be non-empty. `entity` and `revision` may be
  empty. Every field must be valid UTF-8.
- Fields are hashed exactly as given, so normalise them first:
  - **Times** in the protobuf JSON form of a Timestamp: RFC 3339 in UTC
    with `Z`, and fractional seconds in 0, 3, 6 or 9 digits, the fewest
    that hold the value (`2026-12-14T18:00:15Z`,
    `2026-12-14T18:00:15.120Z`). This is what protojson and the TypeScript
    protobuf runtime write for a Timestamp; Go: `eventid.Timestamp`. The
    fraction is kept so two changes in one second don't share an ID.
  - **SHAs** in lowercase hex. **Numbers** in decimal. **Enum values** by
    their full name, as protojson writes them (`STAGE_REVIEW`).
  - **GitHub owner and repo** in lowercase (GitHub treats them
    case-insensitively).
- Go: `github.com/squash-box/floatilla-core/gen/go/eventid`. Shared test
  vectors: `gen/go/eventid/testdata/vectors.json`. The TypeScript runner
  must pass the same vectors.

**Entity forms.** The entity is also `Event.subject`.

| Form | For |
| --- | --- |
| `github:<owner>/<repo>` | A repo: check suites, smoke runs, repo-level actions |
| `github:<owner>/<repo>#<n>` | A pull request |
| `plane:<KEY>` | A Plane work item, for example `plane:FLOAT-31` |
| `schedule:<name>` | A configured schedule |
| `run:<run_id>` | An agent run |
| `action:<action_id>` | An action's outcome |
| `agent_kind:<kind>` | An agent kind (divergence) |
| the correlation | A work item (stall), which is `plane:<KEY>` or, for an unlinked PR, `github:<owner>/<repo>#<n>` |

**Event IDs.** For every event, `source` is `Event.source` and `change` is
`Event.type`. Entity and revision come from the payload:

| Payload | entity | revision |
| --- | --- | --- |
| `github_pull_request_opened` | `github:o/r#n` | head SHA |
| `github_pull_request_synchronized` | `github:o/r#n` | head SHA (after the push) |
| `github_pull_request_ready_for_review` | `github:o/r#n` | head SHA |
| `github_pull_request_closed` | `github:o/r#n` | `closed:<closed_at>` (`Event.occurred_at` is the PR's `closed_at`) |
| `github_review_submitted` | `github:o/r#n` | `review:<review_id>` |
| `github_check_suite_completed` | `github:o/r` | `check_suite:<check_suite_id>:<attempt>` (a re-run keeps the suite ID and bumps the attempt) |
| `github_merge_queue_entry` | `github:o/r#n` | `<state>:<enqueued_at>`, for example `MERGE_QUEUE_STATE_DEQUEUED:2026-12-14T18:30:00.250Z` (see below for a dequeue) |
| `github_smoke_requested` | `github:o/r` | `workflow_run:<workflow_run_id>:<attempt>` |
| `plane_comment_created` | `plane:<KEY>` | `comment:<comment_id>` |
| `plane_issue_updated` | `plane:<KEY>` | `revision` (Plane `updated_at`, normalised) |
| `cli_dispatch` | `plane:<KEY>` | `request:<request_id>` |
| `cli_handoff` | `plane:<KEY>` | `request:<request_id>` |
| `cli_pr_action` | `github:o/r#n` | `request:<request_id>` |
| `schedule_tick` | `schedule:<name>` | `<slot>` as a time in the canonical form above (`2026-12-15T02:00:00Z`), not the cron expression |
| `work_item_stalled` | the correlation | `<stage>:<since>`, for example `STAGE_REVIEW:2026-12-14T10:00:00Z` |
| `divergence_detected` | `agent_kind:<kind>` | `<agent_version>:<metric>:<YYYY-MM-DD>` (UTC date of `occurred_at`: one alert per version, metric and day) |
| `agent_started`, `agent_completed`, `agent_failed` | `run:<run_id>` | empty |
| `agent_progress` | `run:<run_id>` | `checkpoint:<id>` if it carries a posted checkpoint (non-empty `id`), else `progress:<seq>` |
| `action_completed`, `action_failed` | `action:<action_id>` | empty |

A merge-queue dequeue or merge carries the `enqueued_at` of its entry.
GitHub's dequeue webhook doesn't include it, so source-github keeps it from
the enqueue event (and reconcile reads it from the queue entry while one
exists). If it is unknown, for example the enqueue happened while
source-github was down and the entry is gone, source-github uses the
dequeue's own `occurred_at`; a webhook and a later reconcile of that
dequeue may then get different IDs, and the ledger treats the second as a
no-op because the PR is already out of the queue.

A check suite is one event for the repo, whatever the number of PRs (zero,
one or several); `pull_requests` lists them, and rules fan out from there.
Its `correlation_id` is the work item when its PRs belong to exactly one,
and otherwise the subject.

**Action and run IDs.**

| ID | source | entity | revision | change |
| --- | --- | --- | --- | --- |
| `ActionRequest.action_id` | `actions` | the target: `github:o/r#n` for comment, review, update_pull_request and enqueue_merge; `github:o/r` for open_pull_request, rerun_failed_jobs and create_check_run; `plane:<KEY>` of `ticket` (`parent` for create_subissue) for Plane actions | `idempotency_key` | the verb: the args type's subject without `actions.`, for example `github.enqueue_merge` |
| `RunRequest.run_id` | `floatilla` | `correlation_id` | `idempotency_key` | `run` |

`ActionRequest.idempotency_key` is the daemon's idempotency key for a rule,
`<run_id>:<seq>` (the sidecar's counter) for a run, and the gateway's
request ID for a human.

`internal/contract/ids_test.go` is the executable form of these tables: it
derives every fixture's inputs from the message alone and recomputes its
ID.

**Known limits.** A PR's opened, synchronize and ready_for_review events
are keyed by head SHA, so the same event on the same SHA twice (ready,
back to draft, ready again; or a force-push back to an earlier SHA) gets
the same ID and the repeat is dropped as a duplicate. Reconcile sees the
PR's current state, so nothing stays wrong, but the repeat doesn't trigger
rules again. Closing is keyed by `closed_at`, so close, reopen, close
gives two events.

## Conventions

- **Correlation.** A work item's `correlation_id` is `plane:<KEY>`, for
  example `plane:FLOAT-31`, so the CLI can turn a ticket key into a
  correlation without a lookup.
- **Dispatch.** `CliDispatch.ticket` needs only `key` from the CLI; the
  gateway fills in the rest before publishing. An empty `agent_kind` starts
  the flow at story-readiness. `DispatchResponse.duplicate` says the same
  dispatch was already accepted.
- **Refiner replies.** An answer to a refiner round is matched by
  `PlaneCommentCreated.reply_to_comment_id`. Where Plane doesn't thread the
  reply, source-plane falls back to a hidden marker carrying the round's
  `action_id`, which the round's comment and the gateway's answer both
  include.
- **Review verdict.** A review approves when no finding is `BLOCKER` or
  `MAJOR`.
- **Run heartbeat.** The sidecar writes a `RunHeartbeat` to the KV bucket
  `runs` under the key `<run_id>` on each beat; core's watchdog reads it.
- **Control keys.** Owner and repo are lowercased. Tokens in `control` keys
  are escaped so a repo name with dots stays one token: `_` becomes `_5F`,
  then `.` becomes `_2E`. Nobody parses keys: `ControlSetting.repo` and
  `agent_kind` carry the scope.
- **Tracing.** Each root event (hop 0, no causation) starts a W3C trace.
  Every event, action and run it causes carries that trace in
  `traceparent`, with the causing step as the parent span. A correlation
  can hold several traces: a new human or source event on a work item
  starts a new one. `WorkItem.trace_id` is the trace of the item's latest
  event.
- **Action results.** `ACTION_STATUS_COMPLETED` is published on
  `src.<source>.action.completed`; `FAILED`, `REFUSED` and
  `PRECONDITION_FAILED` on `src.<source>.action.failed`, by the source that
  executed (or refused) the action.
- **Requester.** Exactly one of `rule_id`, `run_id` and `human_login` is
  set (a oneof).
- **Gateway errors.** Connect codes: `NotFound` for an unknown run, work
  item, PR or round; `FailedPrecondition` for `StopRun` on a finished run or
  `AnswerPrompt` on a round already answered; `InvalidArgument` for a
  malformed request. A PR action not allowed from the PR's stage is not an
  error: `PrActionResponse.refused_reason` says why, and `GetPrActions`
  lists what is allowed before the user acts.
- **Transcripts.** `GetTranscript` returns the entries so far for a run
  still in progress, with `complete = false`. Page with `after_seq`
  (entries with a greater seq); leave it unset to start at seq 0.
- **Watching.** `WatchEvents` resumes from an opaque cursor, never from a
  time. `ListWorkItems` and `GetWorkItem` return a cursor too, for a
  gap-free list-then-watch. Heartbeats advance the cursor when nothing
  else is sent. `Event.raw` is stripped unless `include_raw` is set.

## Golden fixtures

`fixtures/v2/` holds one JSON fixture per payload type, in canonical
protojson (lowerCamelCase names, enum names as strings, 64-bit integers as
strings, defaults omitted):

- `events/<payload_field>.json`: one full `Event` per payload type;
- `events/agent_completed.<result_field>.json`: one per typed result;
- `actions/<args_field>.json`: one `ActionRequest` per action;
- `run/` and `control/`: `RunRequest`, `RunInit`, `RunManifest`,
  `RunHeartbeat`, `TranscriptEntry` (one per entry kind) and
  `ControlSetting`.

Tests check that each fixture round-trips through the generated Go types
without change, and that no fixture goes unchecked. The fake sources replay
these fixtures.

## Changing the contract

1. Edit `proto/floatilla/v2/`. Only make additive changes: new fields, new
   messages, new enum values, new RPCs. Never renumber or retype a field.
   To remove one, delete it and `reserve` its number and name.
2. Give any new payload or action type a `bus_subject` and a fixture.
3. Run `make generate` and `make check`. `buf lint` and `buf breaking` (against
   the latest `gen/go/v*` tag) run in CI.
4. In the PR, say which desks are affected and get their review.
5. After merge, tag a release: `gen/go/v0.x.y` (bump the minor version for
   additions, and the patch version for documentation only). FLOAT-33 publishes
   the TypeScript package from the same tag.

Until v1.0.0, a breaking change is possible if every desk agrees. CI's
`buf breaking` would block it, so the commit that makes it carries a git
trailer saying what breaks and who agreed:

```
Contract-Breaking: WorkItem.pull_requests retyped; agreed by core, agents, cli
```

The trailer must be in a commit that lands on main. If the PR is
squash-merged, put it in the squash commit's message (the PR body, when
GitHub builds the message from it), not only in a branch commit.

`scripts/buf-breaking.sh` compares against the latest `gen/go/v*` tag,
ignoring prereleases (tags with a `-` suffix). When that comparison finds
breaking changes, it prints them and then passes in two cases:

1. **An agreed break.** A `Contract-Breaking` trailer is in the commits
   being introduced (before v1.0.0 only; from v1.0.0 the trailer is
   ignored).
2. **A break already on main.** The change breaks nothing against the base
   it is introduced onto, so the breaks against the tag were agreed and
   merged earlier. The script says the next tag still needs cutting.
   Nobody needs to copy the trailer onto later changes.

"Being introduced" and "the base" are:

- on a branch push, a pull request or a local run: the merge base with
  main (`origin/main`, else `main`), and the commits after it;
- on a push to main: the commit before the push (`github.event.before`,
  passed in by CI as `CONTRACT_BREAKING_BEFORE`; `HEAD~1` when it is all
  zeros), and the pushed commits.

If that base isn't in the clone (a force-push, a shallow checkout, or no
`main` ref), the script fails with a message saying so rather than
guessing.

After an agreed break merges, cut the next tag promptly: bump the minor
version and repeat the trailer's note in the tag message.
