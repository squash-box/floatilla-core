#!/usr/bin/env bash
# Runs `buf breaking` against the latest contract tag (gen/go/v*, ADR-0014).
# Prerelease tags (with a "-" suffix, for example gen/go/v1.0.0-rc1) are
# ignored. Before the first contract tag exists there is nothing to compare
# with, so it says so and passes.
#
# Escape hatch (pre-v1 only, docs/contract.md): a breaking change the desks
# have agreed to is allowed when a commit being introduced carries the
# trailer
#   Contract-Breaking: <what breaks>; agreed by <desks>
# The breaking changes are still printed, then the check passes.
#
# "Being introduced" is:
#   - CONTRACT_BREAKING_BEFORE..HEAD when that is set (CI sets it to
#     github.event.before on a push to main); HEAD~1..HEAD if it is all
#     zeros (a new branch);
#   - otherwise the commits not on main: origin/main..HEAD (branch pushes,
#     pull requests and local runs).
# So a trailer counts once, for the push or PR that carries it, and never
# for later changes.
set -euo pipefail
cd "$(dirname "$0")/.."

tag="$(git tag --list 'gen/go/v*' --sort=-v:refname | { grep -v -e '-' || true; } | head -n1)"
if [[ -z "$tag" ]]; then
  echo "buf breaking: no contract tag (gen/go/v*) yet; nothing to compare against"
  exit 0
fi
echo "buf breaking: against $tag"
if go tool -modfile=tools/buf.mod buf breaking --against ".git#tag=${tag}"; then
  exit 0
fi

before="${CONTRACT_BREAKING_BEFORE:-}"
if [[ -n "$before" ]]; then
  if [[ "$before" =~ ^0+$ ]]; then
    range="HEAD~1..HEAD"
  else
    range="${before}..HEAD"
  fi
else
  main="origin/main"
  git rev-parse --verify -q "$main" >/dev/null || main="main"
  range="${main}..HEAD"
fi

agreed=""
case "$tag" in
  gen/go/v0.*)
    agreed="$(git log --format='%(trailers:key=Contract-Breaking,valueonly)' "$range" | sed '/^$/d')"
    ;;
  *) ;; # from v1.0.0 on, no escape hatch
esac
if [[ -n "$agreed" ]]; then
  echo "buf breaking: the changes above are breaking, allowed by Contract-Breaking in ${range}:"
  echo "$agreed" | sed 's/^/  /'
  exit 0
fi
echo "buf breaking: breaking changes against $tag, and no Contract-Breaking trailer in ${range} (see docs/contract.md, Changing the contract)"
exit 1
