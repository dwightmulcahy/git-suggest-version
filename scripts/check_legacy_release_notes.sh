#!/usr/bin/env bash
# Audit-only historical Python comparison; no Python runtime dependency.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$root" show 288ed49c1d822730d48a9917544f6a4a8a382a7a:scripts/release_notes.py > "$tmp/legacy.py"
git init -q "$tmp/repo"
cd "$tmp/repo"
git config user.name Test
git config user.email test@example.invalid
git config commit.gpgsign false
git commit --allow-empty -qm 'feat: initial'
git tag v1.0.0
compare() {
  local tag=$1 old=0 new=0
  python3 "$tmp/legacy.py" "$tag" > "$tmp/old" 2> "$tmp/old.err" || old=$?
  bash "$root/scripts/release_notes.sh" "$tag" > "$tmp/new" 2> "$tmp/new.err" || new=$?
  if [[ $old == 0 && $new == 0 ]]; then
    diff -u "$tmp/old" "$tmp/new"
  elif [[ $old != 0 && $new != 0 ]]; then
    test -s "$tmp/old.err"
    test -s "$tmp/new.err"
    test ! -s "$tmp/old"
    test ! -s "$tmp/new"
  else
    echo "Mismatched success/failure for $tag" >&2
    return 1
  fi
  printf 'PASS release notes %s\n' "$tag"
}
compare v1.0.0
git commit --allow-empty -qm 'fix: bug'
git tag v1.0.1
compare v1.0.1
git tag v9.0.0-rc.1
git checkout -qb unrelated HEAD~1
git commit --allow-empty -qm 'feat: unrelated'
git tag v99.0.0
git checkout -q --detach v1.0.1
git commit --allow-empty -qm 'feat: next'
git tag v1.1.0
compare v1.1.0
compare invalid
compare v88.0.0
