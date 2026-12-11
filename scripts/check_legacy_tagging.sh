#!/usr/bin/env bash
set -euo pipefail
root=$(git rev-parse --show-toplevel)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$root" show 288ed49c1d822730d48a9917544f6a4a8a382a7a:git-suggest-version > "$tmp/legacy"
(cd "$root" && go build -o "$tmp/native" ./cmd/git-suggest-version)
export NO_COLOR=1 LC_ALL=C
git init -q "$tmp/repo"
cd "$tmp/repo"
git config user.name Test
git config user.email test@example.invalid
git config commit.gpgsign false
git config tag.gpgsign false
git commit --allow-empty -qm 'chore: initial'
git tag v1.2.3
git commit --allow-empty -qm 'fix: bug'
compare() {
  local tag=$1 answer=$2
  shift 2
  printf '%s' "$answer" | bash "$tmp/legacy" "$@" > "$tmp/old.out" 2> "$tmp/old.err"
  test "$(git cat-file -t "$tag")" = tag
  git for-each-ref --format='%(object) %(contents)' "refs/tags/$tag" > "$tmp/old.tag"
  git tag -d "$tag" >/dev/null
  printf '%s' "$answer" | "$tmp/native" "$@" > "$tmp/new.out" 2> "$tmp/new.err"
  test "$(git cat-file -t "$tag")" = tag
  git for-each-ref --format='%(object) %(contents)' "refs/tags/$tag" > "$tmp/new.tag"
  diff -u "$tmp/old.out" "$tmp/new.out"
  diff -u "$tmp/old.err" "$tmp/new.err"
  diff -u "$tmp/old.tag" "$tmp/new.tag"
  git tag -d "$tag" >/dev/null
}
compare v1.2.4 y -c
compare v1.3.0 y -c --minor
compare v2.0.0 '' --yes --major --json
compare v1.2.4 '' --yes --patch --tag-only
compare v1.2.4 '' --yes
test "$(git tag)" = v1.2.3
