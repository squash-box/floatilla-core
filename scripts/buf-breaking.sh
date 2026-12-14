#!/usr/bin/env bash
# Runs `buf breaking` against the latest contract tag (gen/go/v*, ADR-0014).
# Before the first contract tag exists there is nothing to compare with, so
# it says so and passes.
set -euo pipefail
cd "$(dirname "$0")/.."

tag="$(git tag --list 'gen/go/v*' --sort=-v:refname | head -n1)"
if [[ -z "$tag" ]]; then
  echo "buf breaking: no contract tag (gen/go/v*) yet; nothing to compare against"
  exit 0
fi
echo "buf breaking: against $tag"
exec go tool -modfile=tools/buf.mod buf breaking --against ".git#tag=${tag}"
