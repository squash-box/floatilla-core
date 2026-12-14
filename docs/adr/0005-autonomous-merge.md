# Merging is fully autonomous, with no human approval gate

Agents review, amend and merge. There is no human PR review: the user considers human-in-the-loop PR review overrated. Safety comes instead from:
- separate GitHub App identities for coder, reviewer and merger;
- a reviewer with a fresh context;
- merges through the merge queue, pinned to the approved head commit;
- branch protection;
- merge-watch auto-revert;
- kill switches and a revert-rate fuse.

## Considered Options

- Human approval for merges, by default or per repo: rejected by the user.
