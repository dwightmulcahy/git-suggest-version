#!/usr/bin/env bash
set -euo pipefail
tag=${1:?Expected a stable SemVer tag}
stable='^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
[[ $tag =~ $stable ]] || { echo "Expected a stable SemVer tag" >&2; exit 1; }
commit=$(git rev-parse --verify "refs/tags/$tag^{commit}")
tags=$(git tag --merged "$commit")
previous=$(while IFS= read -r candidate; do
  [[ $candidate =~ $stable ]] || continue
  candidate_commit=$(git rev-parse --verify "refs/tags/$candidate^{commit}") || exit 1
  [[ $candidate_commit != "$commit" ]] || continue
  IFS=. read -r major minor patch <<< "${candidate#v}"
  printf '%s\t%s\t%s\t%s\t%s\n' "$major" "$minor" "$patch" "$([[ $candidate == v* ]] && echo 1 || echo 0)" "$candidate"
done <<< "$tags" | LC_ALL=C sort -t $'\t' -k1,1n -k2,2n -k3,3n -k4,4n | tail -n 1 | cut -f5)
target=$commit
[[ -z $previous ]] || target="refs/tags/$previous..$commit"
printf '## Changes\n\n'
git log --format='- %s (%h)' "$target"
