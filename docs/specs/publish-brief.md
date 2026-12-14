# Publishing brief for desks (conductor, 2026-12-13)

The developer has **approved the ticket breakdown** (to-tickets step 4 is
done), with the amendments in `floatilla-core/docs/specs/amendments-ticket-review.md`.
That file is also posted as a comment on FLOAT-24.

## 1. Revise your proposal

Update your `docs/tickets-proposal.md` with the amendments that apply to your
desk:

- **core:**
  - Remove CORE-07 and CORE-25. Add **two** `ready-for-human` tickets:
    "Account setup" (M0) and "Smoke repo" (M1).
  - Fold the following into your existing tickets, or add tickets where they
    don't fit:
    - the reviewer triggers on green CI;
    - the ci-fixer rules and `github.rerun_failed_jobs`;
    - `github.open_pull_request` and update PR, `github.create_check_run`;
    - `GetStackStatus` and `SearchTickets`;
    - typed refiner rounds;
    - the definition of ready in `RunInit`;
    - the smoke-trigger verification;
    - the transcript schema in the contract;
    - `agent_version` resolved at dispatch;
    - `mint_token` delivered by request/reply.
- **agents:**
  - Remove AGENTS-01 and AGENTS-22 (now core's setup tickets).
  - Move AGENTS-33 (recording) to M1.
  - Add a **ci-fixer agent definition** ticket (M1).
  - The backtest runner is a lab service.
  - The git reverse proxy is confirmed.
  - Pin and vendor Matt Pocock's skills.
- **cli:**
  - Remove CLI-02 (now core's Account setup).
  - Only CLI-07 (the frame) is blocked by CLI-03.
  - Use `GetStackStatus`, `SearchTickets` and typed refiner rounds.
  - Handoff drafts from git only, and accepts a checkpoint the skill has
    already prepared.

## 2. Publish to Plane (Plane MCP tools)

Use the to-tickets issue template, with acceptance criteria as checkboxes.

- Project `409230d2-3a1a-48af-a276-01d33db7508f` (FLOAT).
- **Parent** is the milestone spec issue:

| Milestone | Parent spec issue | Module |
| --- | --- | --- |
| M0 | `0d49b6ec-1703-46c0-bb59-edc71be6e2f1` (FLOAT-25) | `c3736d96-90f4-491c-b9b5-563304c78c60` |
| M1 | `0f8d71b7-e424-469b-aa8a-3eab6f110849` (FLOAT-26) | `59a3280a-6ccc-4d9f-83fe-90915ea355da` |
| M2 | `76d2ca69-7a1f-4429-a5ca-034f50c32172` (FLOAT-27) | `417d6b99-40e0-4f19-b657-6946cc9dc2ab` |
| M3 | `9b4af8d0-de34-4785-b828-7fb64211e0d5` (FLOAT-28) | `9acdb476-8ca7-4d1d-b187-1582fd975d29` |
| M4 | `b6dfd776-05ac-4064-b33c-dbd17d19994e` (FLOAT-29) | `cd7f0411-dcb1-45de-beaa-426cf50774f7` |
| M5 | `873d54dd-6862-4353-b0c5-b67ae89d6ff6` (FLOAT-30) | `7ef090f7-49be-4092-bdb2-aba56a7b6189` |

- **Labels:**

| Label | ID |
| --- | --- |
| `desk:core` | `204d5e8a-871f-4964-b49a-4d3dbe0f40df` |
| `desk:agents` | `f9edc8e2-0567-4f13-a202-b8638f646a89` |
| `desk:cli` | `4971d320-81e6-4c9e-8c77-89596ae12812` |
| `ready-for-agent` | `640ad3c4-cea7-4f2c-a081-07c2f0395e87` |
| `ready-for-human` | `cae1e0bd-1392-43e5-89a7-fa9f8ba5b5b7` |

- **Default state:** Backlog `f9a5a959-c42c-47c0-92c2-a7eeb776d176`.
- **Title:** prefix it with the target repo, for example
  `[core] Daemon skeleton: typed rules dispatch runs exactly once`.
- **Order:** publish in dependency order (blockers first). Add each ticket to
  its module (`module manage_workitems`).
- **Blocked-by links:** use native relations (`workitem_relation create` with
  `relation_type: blocked_by`) for blockers on your own desk, **and** for
  blockers on another desk's tickets that are already published. Core
  publishes first, then agents, then cli. Check the earlier desks'
  `docs/tickets-proposal.md` "Published" table for their FLOAT IDs.
- **Cross-desk needs on a desk that hasn't published yet:** keep them as a
  "Cross-desk needs" section in the description. The conductor will link
  them afterwards.
- **Record the mapping:** when you're done, append a "Published" table to
  your proposal file: local ID → FLOAT-n.

## 3. Rules

- **HTML formatting (Plane renders it wrong otherwise).** `description_html`
  must contain **no newline characters between tags**. A newline inside
  `<ul>` or `<ol>` becomes an empty bullet or a wrong number in Plane. Write
  one continuous string, for example
  `<h2>What to build</h2><p>…</p><ul><li>…</li><li>…</li></ul>`, and nest
  lists as `<li>text<ul><li>…</li></ul></li>`. Newlines are only allowed
  inside `<pre>`.

- Planning only: no code, no repo changes other than your proposal file.
- Don't modify the parent spec issues.
- When you're finished, reply with the number of tickets created, the
  FLOAT range, and anything you couldn't link.
