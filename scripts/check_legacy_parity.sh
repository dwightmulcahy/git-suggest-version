#!/usr/bin/env bash
# Compare the historical CLI with the current binary without touching real tags.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
baseline=288ed49c1d822730d48a9917544f6a4a8a382a7a
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$root" show "$baseline:git-suggest-version" > "$tmp/legacy"
(cd "$root" && go build -o "$tmp/native" ./cmd/git-suggest-version)
export NO_COLOR=1 LC_ALL=C
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
git init -q "$tmp/repo"
cd "$tmp/repo"
git config user.name Test
git config user.email test@example.invalid
git config commit.gpgsign false
git config tag.gpgsign false
git commit --allow-empty -qm 'chore: initial'
git tag v1.2.3
compare() {
  local label=$1 answer=$2 old_status=0 new_status=0
  shift 2
  printf '%s' "$answer" | bash "$tmp/legacy" "$@" > "$tmp/old.out" 2> "$tmp/old.err" || old_status=$?
  printf '%s' "$answer" | "$tmp/native" "$@" > "$tmp/new.out" 2> "$tmp/new.err" || new_status=$?
  if [[ $old_status != "$new_status" ]]; then
    echo "$label: exit status $old_status != $new_status" >&2
    return 1
  fi
  diff -u "$tmp/old.out" "$tmp/new.out"
  diff -u "$tmp/old.err" "$tmp/new.err"
  printf 'PASS %s\n' "$label"
}
compare tagged '' --tag-only
compare tagged-json '' --json
compare tagged-text ''
git commit --allow-empty -qm 'fix: bug'
compare patch '' --tag-only
compare patch-json '' --json
compare patch-text ''
compare decline n -c
compare eof '' -c
compare machine-create '' -c --tag-only
compare major '' -M --json
compare minor '' -m --json
compare patch-override '' -p --json
git commit --allow-empty -qm 'feat: new'
compare feature '' --json
git commit --allow-empty -qm 'feat(api)!: incompatible'
compare breaking '' --json
compare version '' -V
[[ $(git tag) == v1.2.3 ]]
# Compare annotated tag target and message, resetting only the temporary tag.
bash "$tmp/legacy" --yes --tag-only > "$tmp/old.out" 2> "$tmp/old.err"
tag=$(cat "$tmp/old.out")
[[ $(git cat-file -t "$tag") == tag ]]
git for-each-ref --format='%(objecttype) %(object) %(contents)' "refs/tags/$tag" > "$tmp/old.tag"
git tag -d "$tag" >/dev/null
"$tmp/native" --yes --tag-only > "$tmp/new.out" 2> "$tmp/new.err"
[[ $(git cat-file -t "$tag") == tag ]]
git for-each-ref --format='%(objecttype) %(object) %(contents)' "refs/tags/$tag" > "$tmp/new.tag"
diff -u "$tmp/old.out" "$tmp/new.out"
diff -u "$tmp/old.err" "$tmp/new.err"
diff -u "$tmp/old.tag" "$tmp/new.tag"
printf 'PASS annotated tag creation\n'

# Exercise additional history shapes after the annotated-tag comparison.
git tag -d "$tag" >/dev/null
git tag -d v1.2.3 >/dev/null
git tag 1.2.3
git commit --allow-empty -qm 'docs: maintenance'
compare unprefixed '' --tag-only
compare unprefixed-manual '' --minor --json
git tag -d 1.2.3 >/dev/null
git tag snapshot
git tag v9.0.0-rc.1
compare unstable-tags '' --tag-only
compare initial-override '' --patch --json
git tag -d snapshot v9.0.0-rc.1 >/dev/null
git tag v1.2.3
git commit --allow-empty -qm 'fix: "quoted" path'
compare quoted-json '' --json
git commit --allow-empty -qm 'chore: change' -m 'BREAKING CHANGE: incompatible'
compare breaking-footer '' --json
git tag 10.0.0 HEAD~1
compare mixed-prefix '' --tag-only
git checkout -q --detach HEAD~1
git checkout -qb unrelated
git commit --allow-empty -qm 'feat: unrelated'
git tag v99.0.0
git checkout -q --detach HEAD~1
compare unreachable-tag '' --json
git checkout -q --orphan empty
compare empty '' --tag-only
compare empty-json '' --json
compare empty-manual '' --major --json
compare conflicting-overrides '' --major --minor
