#!/usr/bin/env bash
# Runs `buf breaking` against the latest contract tag (gen/go/v*, ADR-0014).
#
# Before the first contract tag exists there is nothing to compare with, so
# it says so and passes.
#
# Escape hatch (pre-v1 only, docs/contract.md): a breaking change the desks
# have agreed to is allowed when a commit since the tag carries the trailer
#   Contract-Breaking: <what breaks>; agreed by <desks>
# The breaking changes are still printed, then the check passes.
set -euo pipefail
cd "$(dirname "$0")/.."

tag="$(git tag --list 'gen/go/v*' --sort=-v:refname | head -n1)"
if [[ -z "$tag" ]]; then
  echo "buf breaking: no contract tag (gen/go/v*) yet; nothing to compare against"
  exit 0
fi
echo "buf breaking: against $tag"
if go tool -modfile=tools/buf.mod buf breaking --against ".git#tag=${tag}"; then
  exit 0
fi

agreed="$(git log --format='%(trailers:key=Contract-Breaking,valueonly)' "${tag}..HEAD" | sed '/^$/d')"
case "$tag" in
  gen/go/v0.*) ;;
  *) agreed="" ;; # from v1.0.0 on, no escape hatch
esac
if [[ -n "$agreed" ]]; then
  echo "buf breaking: the changes above are breaking, allowed by Contract-Breaking:"
  echo "$agreed" | sed 's/^/  /'
  exit 0
fi
echo "buf breaking: breaking changes against $tag (see docs/contract.md, Changing the contract)"
exit 1
