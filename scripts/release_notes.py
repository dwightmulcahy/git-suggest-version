"""Produce release notes from reachable stable tags."""
import re
import subprocess
import sys

STABLE = re.compile(r"v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def main(tag):
    if not STABLE.fullmatch(tag):
        raise SystemExit("Expected a stable SemVer tag")
    ref = f"refs/tags/{tag}"
    commit = git("rev-parse", "--verify", f"{ref}^{{commit}}")
    candidates = []
    for candidate in git("tag", "--merged", commit).splitlines():
        match = STABLE.fullmatch(candidate)
        if match and git("rev-parse", f"refs/tags/{candidate}^{{commit}}") != commit:
            candidates.append((tuple(map(int, match.groups())), candidate.startswith("v"), candidate))
    previous = max(candidates)[2] if candidates else None
    target = f"refs/tags/{previous}..{commit}" if previous else commit
    print(f"# git-suggest-version {tag}\n\n## Changes\n")
    print(git("log", "--format=- %s (%h)", target))


if __name__ == "__main__":
    main(sys.argv[1])
