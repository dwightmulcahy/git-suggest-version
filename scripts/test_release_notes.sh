#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
git config user.name Test
git config user.email test@example.invalid
git commit --allow-empty -qm 'feat: initial'
git tag v1.2.0
git tag 1.2.0
git commit --allow-empty -qm 'fix: next'
git tag v1.10.0
git tag v9.0.0-rc.1
git checkout -qb unrelated
git commit --allow-empty -qm 'feat: unrelated'
git tag v99.0.0
git checkout -q -
git commit --allow-empty -qm 'feat: release'
git tag -a v2.0.0 -m release
git tag 2.0.0
for tag in v1.2.0 1.2.0 v1.10.0 v2.0.0 2.0.0; do
  python3 "$root/scripts/release_notes.py" "$tag" > expected
  bash "$root/scripts/release_notes.sh" "$tag" > actual
  diff -u expected actual
done
for tag in v9.0.0-rc.1 v01.2.3 v8.8.8; do
  if bash "$root/scripts/release_notes.sh" "$tag" > actual 2>/dev/null; then
    echo "Unexpected success for $tag" >&2
    exit 1
  fi
done
