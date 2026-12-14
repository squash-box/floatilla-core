# Issue tracker: Plane

Issues and specs for floatilla-core live in Plane:

- Workspace: `floatilla`
- Project: `floatilla`, identifier `FLOAT` (tickets are `FLOAT-123`)

## How to reach Plane

- **Local sessions (a developer's Claude Code):** use the Plane MCP server's tools.
  If they aren't available in the session, ask the user rather than calling the API directly.
- **Floatilla agents (sandboxed runs):** use the Plane API through floatilla's
  `source-plane` actions (`actions.plane.*`). An agent's allowed operations come
  from its agent definition's action allow-list, and the source enforces it
  (see docs/architecture-v2.md §2.1). Agents never hold a Plane token themselves.

## Conventions

- Refer to tickets by key: `FLOAT-123`. Branches start with the key
  (`FLOAT-123/short-slug`) and PR titles include `[FLOAT-123]`, so the linker
  can connect PRs to stories.
- A spec is the description of a parent issue; implementation tickets are
  sub-issues of it, one ticket per issue.
- Triage state is a label (see `triage-labels.md`).
- Conversation happens in issue comments.

## When a skill says "publish to the issue tracker"

Create an issue in the `floatilla` project (sub-issue of the spec when there is one).

## When a skill says "fetch the relevant ticket"

Fetch the issue by its `FLOAT-*` key, including its comments.
