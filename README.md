# git-suggest-version

**Know your next release version before you tag it.**

[![CI](https://github.com/dwightmulcahy/git-suggest-version/actions/workflows/ci.yml/badge.svg)](https://github.com/dwightmulcahy/git-suggest-version/actions/workflows/ci.yml)
[![Native artifacts](https://github.com/dwightmulcahy/git-suggest-version/actions/workflows/go-artifacts.yml/badge.svg)](https://github.com/dwightmulcahy/git-suggest-version/actions/workflows/go-artifacts.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, native Go Git subcommand that recommends your next [Semantic Version](https://semver.org/) from [Conventional Commits](https://www.conventionalcommits.org/). Only Git is required at runtime.

![Illustrative terminal session showing a minor version recommendation](docs/images/recommendation.svg)

## Install

**Homebrew (macOS and Linux)**

```sh
brew install dwightmulcahy/tap/git-suggest-version
```

Upgrade with `brew upgrade git-suggest-version`.

**Native binaries:** See [GitHub Releases](https://github.com/dwightmulcahy/git-suggest-version/releases). Native Go releases provide Linux and macOS binaries for amd64 and arm64. Download the matching binary and SHA256SUMS, then verify the matching checksum before installing. Older releases may still contain the legacy script.

**Build from source** (Go 1.23+):

```sh
go install github.com/dwightmulcahy/git-suggest-version/cmd/git-suggest-version@latest
```

Source builds report `development` with `--version` unless the version is injected at link time. Release binaries and Homebrew installs report the release tag.

Alternatively, clone the repository and run `go build -o git-suggest-version ./cmd/git-suggest-version`, then install the executable in a directory on PATH.

### Optional Zsh alias

Add this shortcut to your `~/.zshrc`:

```zsh
alias gsv='git suggest-version'
```

Reload your shell configuration:

```zsh
source ~/.zshrc
```

Then use the shorter command with any existing option:

```zsh
gsv
gsv -h
gsv --tag-only
gsv -M
gsv -c
```

## Quick start

Inside a Git repository:

```sh
git suggest-version             # Recommend a version
git suggest-version --tag-only  # Print only the tag
git suggest-version --json      # Structured result
git suggest-version -c          # Confirm before creating a local tag
```

By default, no tags are created. The tool never pushes tags.

## How it works

A stable tag on HEAD takes priority. Otherwise the tool finds the highest stable SemVer tag reachable from HEAD and examines commits since that tag.

| Change | Example | Bump from v1.2.3 |
|---|---|---|
| Breaking | `feat(api)!: remove endpoint` or `BREAKING CHANGE:` footer | **v2.0.0** |
| Feature | `feat(auth): add OAuth2` | **v1.3.0** |
| Fix or other change | `fix(db): repair timeout` | **v1.2.4** |

Breaking changes take precedence over features, then fixes and other changes. Unrelated tags, prereleases, build metadata and invalid SemVer tags are ignored. Both prefixed and unprefixed stable tags are supported; equal versions prefer the v-prefixed tag. With no stable tag, the baseline is v0.0.0 and the first automatic recommendation is v0.1.0 unless a breaking change calls for v1.0.0. An already-tagged HEAD or empty repository does not produce a new release recommendation.

## Manual overrides

Choose a bump explicitly when commit classification does not reflect your release intent.

![Illustrative terminal session showing major, minor and patch overrides](docs/images/overrides.svg)

Overrides are mutually exclusive and preserve the already-tagged and empty-repository safeguards.

## Create a local tag

Use `-c` in text mode to confirm interactively. With `--json` or `--tag-only`, `-c` alone prints the recommendation without creating a tag. Use `-y` to create an annotated tag without prompting in any format.

![Illustrative terminal session showing confirmation and local tag creation](docs/images/tagging.svg)

Review the tag before pushing it. The tool never publishes a release.

## Automation

```sh
TAG=$(git suggest-version --tag-only)
printf '%s\n' "$TAG"
git suggest-version --json
```

Example JSON:

```json
{"status":"ok","current":"v1.2.3","suggested":"v1.3.0","bump":"minor","reason":"Found new feature -> a1b2c3d feat(auth): add OAuth2"}
```

JSON and tag-only output remain machine-readable. With `--yes`, tag creation confirmation goes to stderr. Human output uses terminal colors when supported; disable them with `--no-color` or a nonempty `NO_COLOR`.

## CLI reference

| Option | Description |
|---|---|
| `-c, --create` | Prompt before creating an annotated local tag |
| `-y, --yes` | Create an annotated local tag without prompting |
| `-M, --major` | Force a major bump |
| `-m, --minor` | Force a minor bump |
| `-p, --patch` | Force a patch bump |
| `--tag-only` | Print only the suggested tag |
| `--json` | Print structured JSON |
| `--no-color` | Disable ANSI colors |
| `-V, --version` | Print the installed tool version |
| `-h, --help` | Show help |

## Development and releases

```sh
make test       # Go regression tests
make go-check   # Vet, race tests and 100% statement coverage gate
```

CI runs on Linux and macOS. Native releases are triggered only by manually pushed stable SemVer tags, and publish four platform binaries, release notes and SHA256SUMS. Verify downloaded assets with `sha256sum -c SHA256SUMS` (Linux) or `shasum -a 256 -c SHA256SUMS` (macOS) when all listed files are present.

The [Homebrew tap](https://github.com/dwightmulcahy/homebrew-tap) discovers releases automatically. The optional HOMEBREW_TAP_TOKEN secret enables immediate synchronization; otherwise the scheduled tap sync handles updates.

Terminal illustrations use representative example commits and are not live screenshots.

## License

[MIT](LICENSE)
