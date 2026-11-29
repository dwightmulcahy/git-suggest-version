"""Produce release notes from reachable stable tags."""
import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(['git', *args], text=True).strip()


def main(tag):
    tags = git('tag', '--merged', f'{tag}^').splitlines() if git('rev-list', '--count', tag) != '1' else []
    stable = [t for t in tags if re.fullmatch(r'v\d+\.\d+\.\d+', t)]
    previous = max(stable, key=lambda t: tuple(map(int, t[1:].split('.'))), default=None)
    target = f'{previous}..{tag}' if previous else tag
    print(f'# git-suggest-version {tag}\n\n## Changes\n')
    print(git('log', '--format=- %s (%h)', target))


if __name__ == '__main__':
    main(sys.argv[1])
