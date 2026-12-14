# Floatilla v2: grilling log

This is a running record of decisions from the grilling rounds. When the
frontier is empty, it becomes the input to the spec, and from there to the
FLOAT tickets in Plane.

## Settled before grilling (2026-12-12/13)

- Event-driven core: source containers (GitHub, Plane) → NATS JetStream → daemons
  apply rules → launch agents or perform actions.
- Write-back actions go through the source containers.
- Ingress: webhooks, plus a reconcile poll.
- The whole stack is fully hostable locally as well as in the cloud.
- Three repos: floatilla-core, floatilla-agents, floatilla-cli.
- Merging is fully autonomous, with no human approval gate.
- Observability uses OTLP, with `grafana/otel-lgtm` behind a compose profile
  locally.
- **The current code is a discarded POC.** v2 is an industrialised rebuild; its
  lessons are below.

## Round 1

**Q1: POC lessons and v2 principles.** User answer, 2026-12-13:

- **Automated review.** Human PR review is overrated. Agents review, amend and
  merge.
- **A definition of good is tracked.** Divergence from it is measured
  periodically, either every *X runs* or every *N time*.
- **Local → cloud handoff.** Prototype or spike something locally, generate a
  ticket from it, and hand it off to a cloud agent.
- **Agents are one-shot, with limited resources.** Bypassing permissions is
  fine: agents can only reach what we provision, so **provisioning is the
  security boundary**, not prompts asking permission per tool.
- **Console only.** The CLI/TUI shows work lists, including **stalled items**.
  A terminal-only environment is fine, with no web UI.
- **Event-driven, with rich logging and task tracking**, so that changes to
  **prompts and workflows** can be scored and backtested.

## Round 2 (2026-12-13)

| # | Decision |
| --- | --- |
| Q2 | **Go** for all core services. |
| Q3 | Support **both Claude and Codex** as agent harnesses (shape decided in round 3). |
| Q4 | **Sidecar outside the sandbox**: bridges the bus, holds tokens, enforces egress, sends heartbeats, uploads transcripts. (User chose this over a runner-only sandbox.) |
| Q5 | Use whatever is **most compatible locally**, which means **plain Docker as the default runtime**, behind a runtime interface. gVisor is optional where the host supports it. |
| Q6 | CLI/TUI in **Go + Bubble Tea**. |
| Q7 | **protobuf** (+ buf, Connect). |
| Q8 | **Fresh start**. The POC is tagged; v2 starts clean in the three repos. |
| Q9 | The "Ready for agent" Plane state is **legacy**. Flows are **triggered from the TUI, or later by a dispatcher**; Plane state isn't the trigger. |
| Q10 | **Yes**: a `refiner` agent grills the story's author through Plane comments. |
| Q11 | **Yes**: v1 is story-readiness, refiner, code-worker, reviewer, the merge action, and merge-watch with auto-revert. Teams and WhatsApp are out of scope. |
| Q12 | **Floatilla first** (dogfooding). |
| Q13 | **Yes, set up Plane as efficiently as possible**. That means the convention already in `docs/agents/issue-tracker.md`: the spec is a parent issue, and tickets are its sub-issues with blocking relations. Labels created: the five triage labels plus `desk:core`, `desk:agents` and `desk:cli`. Modules come from the spec's milestones. |

## Round 3 (2026-12-13)

| # | Decision |
| --- | --- |
| Q3 | Harness adapters in the TypeScript runner: Claude Agent SDK and Codex SDK. Transcripts and events use one common format. Agent definitions don't depend on the harness; `agent_version` includes harness and model. |
| Q14 | **The reviewer never amends.** It reports **as many findings as possible in one pass**, with clear, actionable recommendations, so that an amend worker can resolve as much as possible in as few revisions as possible. This avoids endless cycles that fix similar items one at a time. |
| Q15 | Yes. Divergence is measured at whichever comes first, every X runs or every N days, plus a backtest gate on every prompt, rule or workflow change. |
| Q16 | **Agents cannot modify the definition of good.** (Enforcement mechanism decided in round 4.) |
| Q17 | **Handoff is different from my proposal.** Locally, a developer picks up a Plane ticket using an **`implement-ticket` skill** in the repo (to be built), which takes a ticket through the project lifecycle. Once the exploratory, spike-like part is done, the ticket is **handed off to the cloud for completion**. |
| Q18 | Yes. Stalled means no events for longer than a per-state threshold; it's published as `workitem.stalled`, shown in the TUI, and rules can act on it. |
| Q19 | Yes, both: deterministic rules replay and agent replay in `lab`. |
| Q20 | The harness is configurable per agent kind, but **the reviewer is Claude by default**. The user's production experience is that Codex reviews are worse than Claude's. Reviewer independence comes from a **fresh context with no implementation history** (no coder transcript), not from a different provider. |
| Q21 | Starts on **locally hosted Docker**, and wants to **use subscriptions** (feasibility answered in round 4). |
| Q22 | Yes. The sidecar's egress proxy injects all credentials, so the sandbox holds no secrets. |
| Q23 | Yes. v1 is triggered by TUI/CLI dispatch (`src.cli.dispatch`); an automatic dispatcher comes later and emits the same event. Plane events are used for comments and edits. |
| Q24 | Yes. Plane states: Backlog, Todo, In Progress, Needs you, In review, Done, Cancelled, with floatilla writing the transitions. Delete "Ready for agent" and "Agent working". |

## Round 4 (2026-12-13)

| # | Decision |
| --- | --- |
| Q21 | Subscriptions: possible for Claude through the `claude setup-token` OAuth token injected by the sidecar. Caveats: shared rate limits, estimated cost, Anthropic's terms on offering subscription login to others. Codex rotating auth makes subscription use awkward. |
| Q24 | Done. "Ready for agent" and "Agent working" have been deleted from FLOAT. |
| Q25 | **`amender` is its own agent kind**, with its own rubric (findings resolved per revision, revisions needed to reach approval). |
| Q26 | Yes: a structured review result (all findings in one pass, severity, location, recommendation, optional patch, pattern findings, verdict). **The review → amend cycle cap is configurable.** |
| Q27 | The user asked to be sold on a separate rubrics repo. Argument and alternative are in round 5. |
| Q28 | Yes: a `floatilla-skills` plugin repo, enabled in each repo through project settings and built into the sandbox image. |
| Q29 | Yes, the lifecycle with a checkpoint comment after each step. The user asked how a cloud worker refines a ticket that isn't ready; answer in round 5. |
| Q30 | Yes: handoff pushes the WIP branch, writes a handoff checkpoint, and dispatches with `resume_from: checkpoint`. |
| Q31 | Yes, the Claude subscription through the OAuth token, plus Claude API keys. **No OpenAI or Codex in v1; that's a later revision** (keep the harness interface). **Concurrency cap of 4.** |
| Q32 | Yes: the definition of ready is problem statement, acceptance criteria, target repo, one-PR scope, no unanswered questions, no unresolved blockers. |

## Round 5 (2026-12-13)

| # | Decision |
| --- | --- |
| Q27 | Yes: a separate **`floatilla-rubrics`** repo, never provisioned to any agent. Its protection is GitHub access control, not code that agents can edit, and agents can't see the scoring rubrics. |
| Q29/Q33 | Yes: a cloud refiner grills **asynchronously through Plane comments**. Each round is one comment with numbered questions and recommended answers. The ticket goes to Needs you, and a reply comment (from Plane or the TUI's Needs-you inbox) resumes the refiner. |
| Q34 | Yes: **v1 is local only**, built cloud-ready. Cloud hosting, auth and multi-user come later. |
| Q35 | Yes: **locally, GitHub is polled as quickly as possible**. Use conditional requests (ETag/`If-None-Match`; 304s don't count against the rate limit) to poll at a target of ~5 s. Webhooks are supported but off locally. |
| Q36 | Yes: three GitHub Apps (`floatilla-coder`, `floatilla-reviewer`, `floatilla-merger`), created manually by the user with a guide. |
| Q37 | Yes: `agents/<kind>.yaml`, validated against a proto schema; git commit plus content hash form `agent_version`. |
| Q38 | Yes: the ledger uses Postgres. |
| Q39 | Yes to the seven views, **plus PR stage control**: the user can enrol a PR in any lifecycle stage from the TUI (promote draft → ready, request amendments, re-review, merge, and so on). The user wants a **TUI design spec to take into a Claude Design session**: `floatilla-cli/docs/tui-design-brief.md`. |
| Q40 | Yes: test at the highest seam (contract tests with embedded NATS, fake sources replaying fixtures, scripted harness end to end, nightly live smoke test, TDD for acceptance criteria). |

## Round 6 (2026-12-13): frontier empty

| # | Decision |
| --- | --- |
| Q41 | Milestones: **M0** Foundations → **M1** First loop (dispatch → code → review → amend → merge on a Claude subscription) → **M2** Plane loop (readiness, refiner, Needs you, stalled, PR stage control) → **M3** Local ↔ cloud (implement-ticket skill, handoff, checkpoints) → **M4** Quality (archive, scores, rubrics, replays, divergence) → **M5** Safety net (merge-watch auto-revert, fuses). Tracing, transcripts and manifests are captured from M1. |
| Q42 | Out of v1: cloud hosting, the automatic dispatcher, OpenAI/Codex, shadow mode, risk tiers, Teams/WhatsApp, merge-watch signals beyond main CI. |
| Q43 | Plane: one parent spec issue per milestone, plus an overview issue. Tickets are sub-issues labelled by desk + `ready-for-agent`, linked by blocked-by relations. |

The user confirmed a shared understanding and asked for the specs to be written.

## Round 7: ticket review (2026-12-13)

| # | Decision |
| --- | --- |
| Q44 | Yes. Merge the setup tickets into two `ready-for-human` tickets: account setup (repos, Apps, rulesets and merge queue on all repos, plus the approval spike), and the smoke repo plus secret. |
| Q45 | The user asks whether exposing the definition of ready lets it be gamed. Answer in round 8. |
| Q46 | Yes. Recording tool input and output moves to M1. |
| Q47 | **The reviewer waits for green CI. If CI fails, a CI-fix worker takes over** (new agent kind; details in round 8). |
| Q48 | The user asks whether the smoke test can be triggered by a dispatcher call from GitHub Actions with a secret only Actions knows. Answer in round 8. |
| Q49 | Yes. Only the TUI frame (V0) waits for the design package. |
| Q50 | Yes. Core adds `GetStackStatus` and `SearchTickets`, and the contract gets typed refiner question rounds. |
| Q51 | Yes. No labelling screen in v1. |
| Q52 | Yes. Granularity stays as proposed. |

Technical calls accepted without objection: git through a reverse proxy in the sidecar; `github.open_pull_request` action; backtest runner as a lab service; backtest results posted as check runs from the local stack; generated code on GitHub Packages and git tags; Matt Pocock's skills pinned and vendored in the image; agent definitions mounted at a pinned commit, with `agent_version` resolved at dispatch; tokens to the sidecar by request/reply; handoff drafts written by the skill, the CLI drafting from git only.

## Round 8 (2026-12-13)

| # | Decision |
| --- | --- |
| Q45 | Yes. The **definition of ready is visible** to readiness and refiner runs as instructions. **Their scoring is hidden** in rubrics plus outcome labels (first-time merge, bounce-backs, reverts). ADR-0010 is amended. |
| Q48 | Yes. The smoke test is triggered by a **scheduled GitHub Actions workflow** that fires a dispatch event in the throwaway repo. `source-github` verifies that it came from that workflow (actor `github-actions[bot]`, repo, workflow) and emits `smoke.requested`. No secrets leave the laptop. Once the stack is in the cloud, the workflow calls the gateway's `Dispatch` with an API key. |
| Q53 | Yes. A new agent kind, **`ci-fixer`**: runs on CI failure for floatilla-written or adopted PRs, after one automatic re-run of failing jobs; gets the logs, diff and ticket; pushes a fix; configurable attempt cap (default 3) then stalled; own definition of good (green without weakening tests). In M1. |
| Q54 | Yes. **Every new commit goes through CI before review**: push → CI → (ci-fixer if red) → reviewer only on green. |
