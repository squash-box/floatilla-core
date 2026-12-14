#!/usr/bin/env bash
# Runs `buf breaking` against the latest contract tag (gen/go/v*, ADR-0014).
# Prerelease tags (with a "-" suffix, for example gen/go/v1.0.0-rc1) are
# ignored. Before the first contract tag exists there is nothing to compare
# with, so it says so and passes.
#
# When the contract breaks against the tag, the change passes only if:
#   1. (pre-v1 only) a commit being introduced carries the trailer
#        Contract-Breaking: <what breaks>; agreed by <desks>
#      which is how an agreed break gets in; or
#   2. it doesn't break against the base it is introduced onto, so the break
#      is one already agreed on main and only the tag is missing.
# The breaking changes are printed either way.
#
# "Being introduced" is base..HEAD, where base is:
#   - CONTRACT_BREAKING_BEFORE when that is set (CI sets it to
#     github.event.before on a push to main), or HEAD~1 if it is all zeros;
#   - otherwise the merge base with main (origin/main, else main): branch
#     pushes, pull requests and local runs.
set -euo pipefail
cd "$(dirname "$0")/.."

BUF=(go tool -modfile=tools/buf.mod buf)

fail() {
  echo "buf breaking: $*" >&2
  exit 1
}

tag="$(git tag --list 'gen/go/v*' --sort=-v:refname | { grep -v -e '-' || true; } | head -n1)"
if [[ -z "$tag" ]]; then
  echo "buf breaking: no contract tag (gen/go/v*) yet; nothing to compare against"
  exit 0
fi
echo "buf breaking: against $tag"
if "${BUF[@]}" breaking --against ".git#tag=${tag}"; then
  exit 0
fi

before="${CONTRACT_BREAKING_BEFORE:-}"
if [[ -n "$before" ]]; then
  if [[ "$before" =~ ^0+$ ]]; then
    base="$(git rev-parse HEAD~1)"
  else
    git cat-file -e "${before}^{commit}" 2>/dev/null ||
      fail "CONTRACT_BREAKING_BEFORE=${before} is not a commit in this clone (force-push, or a shallow checkout?); can't tell which commits this push introduces"
    base="$before"
  fi
else
  main=""
  for ref in origin/main main; do
    if git rev-parse --verify -q "${ref}^{commit}" >/dev/null; then
      main="$ref"
      break
    fi
  done
  [[ -n "$main" ]] || fail "neither origin/main nor main exists in this clone (fetch it, or check out with fetch-depth: 0); can't tell which commits this change introduces"
  base="$(git merge-base HEAD "$main")" || fail "HEAD has no merge base with ${main}"
fi
range="${base}..HEAD"

case "$tag" in
  gen/go/v0.*)
    agreed="$(git log --format='%(trailers:key=Contract-Breaking,valueonly)' "$range" | sed '/^$/d')"
    if [[ -n "$agreed" ]]; then
      echo "buf breaking: the changes above are breaking, allowed by Contract-Breaking in ${range}:"
      echo "$agreed" | sed 's/^/  /'
      exit 0
    fi
    ;;
  *) ;; # from v1.0.0 on, no escape hatch
esac

echo "buf breaking: no Contract-Breaking trailer in ${range}; checking against the base ${base:0:12}"
if "${BUF[@]}" breaking --against ".git#ref=${base}"; then
  echo "buf breaking: this change breaks nothing against its base; the breaks above against ${tag} are already on main."
  echo "buf breaking: cut the next contract tag (bump the minor version) so the comparison catches up."
  exit 0
fi
fail "breaking changes against ${base:0:12}, with no Contract-Breaking trailer in ${range} (see docs/contract.md, Changing the contract)"
