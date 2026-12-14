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
- `make generate` runs `buf generate` and overwrites files in place. It does
  not delete anything: if you remove or rename a `.proto` file, delete its
  generated `.pb.go` file yourself. CI fails if `gen/go` doesn't match
  `proto/`.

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
- `Event.type` is the subject without its first token, with placeholders
  filled: `pull_request.opened`, `reviewer.completed`, `action.completed`.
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
- Fields are hashed exactly as given, so normalise them first: timestamps
  as RFC 3339 in UTC with no fractional seconds, SHAs in lowercase.
- Go: `github.com/squash-box/floatilla-core/gen/go/eventid`. Shared test
  vectors: `gen/go/eventid/testdata/vectors.json`. The TypeScript runner
  must pass the same vectors.

**Inputs by kind:**

| ID for | source | entity | revision | change |
| --- | --- | --- | --- | --- |
| GitHub PR event | `github` | `github:<owner>/<repo>#<n>` | head SHA | `pull_request.opened` etc. |
| GitHub review | `github` | `github:<owner>/<repo>#<n>` | `review:<review_id>` | `pull_request_review.submitted` |
| GitHub check suite | `github` | `github:<owner>/<repo>#<n>` | `check_suite:<id>` | `check_suite.completed` |
| Plane comment | `plane` | `plane:<KEY>` | `comment:<comment_id>` | `comment.created` |
| Plane issue update | `plane` | `plane:<KEY>` | Plane `updated_at` | `issue.updated` |
| CLI request | `cli` | `plane:<KEY>` or `github:<owner>/<repo>#<n>` | a request token from the gateway | `dispatch.requested` etc. |
| Schedule tick | `schedule` | `schedule:<name>` | slot time | `tick.fired` |
| Agent event | `agent` | `run:<run_id>` | progress: `checkpoint:<id>` if it carries a checkpoint, else `progress:<seq>` (the sidecar's counter); other verbs: empty | `<kind>.started` etc. |
| Action | `actions` | the target entity | the daemon's idempotency key, or `<run_id>:<seq>` from a run | `github.enqueue_merge` etc. |
| Run | `floatilla` | the correlation | the daemon's idempotency key | `run` |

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
- **Control keys.** Tokens in `control` keys are escaped so a repo name with
  dots stays one token: `_` becomes `_5F`, then `.` becomes `_2E`. Nobody
  parses keys: `ControlSetting.repo` and `agent_kind` carry the scope.
- **Gateway errors.** Connect codes: `NotFound` for an unknown run, work
  item, PR or round; `FailedPrecondition` for `StopRun` on a finished run or
  `AnswerPrompt` on a round already answered; `InvalidArgument` for a
  malformed request. A PR action not allowed from the PR's stage is not an
  error: `PrActionResponse.refused_reason` says why, and `GetPrActions`
  lists what is allowed before the user acts.
- **Transcripts.** `GetTranscript` returns the entries so far for a run
  still in progress, with `complete = false`.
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
   messages, new enum values, new RPCs. Never renumber, retype or remove a
   field; mark it `deprecated` and `reserved` instead.
2. Give any new payload or action type a `bus_subject` and a fixture.
3. Run `make generate` and `make check`. `buf lint` and `buf breaking` (against
   the latest `gen/go/v*` tag) run in CI.
4. In the PR, say which desks are affected and get their review.
5. After merge, tag a release: `gen/go/v0.x.y` (bump the minor version for
   additions, and the patch version for documentation only). FLOAT-33 publishes
   the TypeScript package from the same tag.

Until v1.0.0, a breaking change is possible if every desk agrees. It must
still bump the minor version and be called out in the tag message.
