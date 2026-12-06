# git-suggest-version

A lightweight Git subcommand with no additional package dependencies (requires only Git at runtime) that analyzes commit logs since your last Semantic Version (SemVer) tag and recommends the next logical version bump based on [Conventional Commits](https://www.conventionalcommits.org/).

---

## Key Features

- **Conventional Commit Parsing:** Automatically detects `feat:`, `fix:`, `refactor:`, `chore:`, and breaking changes.
- **Breaking Change Detection:** Catches `BREAKING CHANGE:` headers/footers as well as scope breaker syntax (e.g., `feat(api)!:` or `fix!:`).
- **Multi-Line Body Inspection:** Scans full commit bodies for `BREAKING CHANGE:` footers, ensuring breaking updates aren't missed even if not in the summary line.
- **Tagged HEAD Awareness:** Immediately alerts you if the current `HEAD` is already tagged, preventing redundant bumps.
- **Git Native Integration:** Installs as a `git-*` binary so you can execute it natively as `git suggest-version`.
- **Interactive Mode:** Optionally prompt to create an annotated local Git tag on the fly (`-c` / `--create`).
- **CI/CD Ready:** Offers structured JSON (`--json`) and raw string output (`--tag-only`) for automated deployment workflows.

---

## Installation

### Homebrew (macOS & Linux)

```bash
brew install dwightmulcahy/tap/git-suggest-version
```

Upgrade with `brew upgrade git-suggest-version`. A release reaches the tap within minutes when the repository has the `HOMEBREW_TAP_TOKEN` secret (a fine-grained token for `dwightmulcahy/homebrew-tap` with Contents read and write); otherwise at the tap's next daily sync.

### Manual (macOS & Linux)

Download the native binary matching your OS (linux or darwin) and architecture (amd64 or arm64) from the GitHub release. Verify the checksums before installing.

```bash
mkdir -p ~/.local/bin
install -m 755 git-suggest-version-darwin-arm64 ~/.local/bin/git-suggest-version
```

Replace the example asset name with your platform's asset. Ensure ~/.local/bin is in PATH. To build from source with Go 1.23 or newer, run `go build -o git-suggest-version ./cmd/git-suggest-version`.

---

## How It Works

`git-suggest-version` inspects the commit messages between the highest stable SemVer tag reachable from `HEAD` (`vX.Y.Z` or `X.Y.Z`) and `HEAD`. Nonversion tags, prereleases, build metadata, leading-zero components and tags on unrelated branches are ignored. When equal versions exist, the `v`-prefixed tag wins. If HEAD has a valid stable tag, no upgrade is recommended. With no reachable stable tag, the baseline is `v0.0.0`.

| Bump Level | Conventional Commit Pattern | Example |
| :--- | :--- | :--- |
| **MAJOR** | Contains `BREAKING CHANGE:` header/footer or `!` scope breaker | `feat(api)!: drop deprecated v1 endpoints` |
| **MINOR** | Starts with `feat:` or `feat(scope):` | `feat(auth): add OAuth2 provider` |
| **PATCH** | Starts with `fix:`, `fix(scope):`, or default fallback | `fix(db): resolve connection pool timeout` |

---

## Usage & CLI Reference

Run the command from within **any Git repository**:

```bash
git suggest-version [OPTIONS]
```

### Options

| Flag | Description |
| :--- | :--- |
| `-c`, `--create` | Prompts to create an annotated local Git tag if a version bump is recommended. |
| `-y`, `--yes` | Create an annotated local tag without prompting (also works with JSON and tag-only output). |
| `-M`, `--major` | Override automatic detection with a major version bump. |
| `-m`, `--minor` | Override automatic detection with a minor version bump. |
| `-p`, `--patch` | Override automatic detection with a patch version bump. |
| `--tag-only` | Outputs **only** the target tag string (`v1.3.0`). Useful for script piping. |
| `--no-color` | Disable ANSI colors in terminal output. |
| `--json` | Outputs execution result as structured JSON. |
| `-V`, `--version` | Show the installed tool version (works outside a Git repository). |
| `-h`, `--help` | Displays help information. |

---

### Manual bump overrides

Choose exactly one bump level when commit classification does not reflect your intended release. From `v1.2.3`, assuming untagged commits:

```bash
git suggest-version --major --tag-only  # v2.0.0
git suggest-version --minor --tag-only  # v1.3.0
git suggest-version --patch --tag-only  # v1.2.4
git suggest-version -m -y               # Create v1.3.0 locally
```

An override takes precedence over Conventional Commits and the initial-release rule (an explicit patch from the untagged baseline yields `v0.0.1`). Conflicting bump levels are rejected. The existing already-tagged HEAD and empty-repository protections still apply. Overrides do not create a tag unless combined with `--create` or `--yes`; no tags are pushed automatically. JSON reports the chosen bump and a manual-override reason.

## Usage Examples

### 1. Default Terminal Output
```bash
$ git suggest-version
Current tag:  v1.2.3
Suggested:    v1.3.0 (minor bump)
Reason:       Found new feature -> a1b2c3d feat(auth): add token refresh
```

### 2. Interactive Tag Creation
```bash
$ git suggest-version -c
Current tag:  v1.2.3
Suggested:    v1.3.0 (minor bump)
Reason:       Found new feature -> a1b2c3d feat(auth): add token refresh

Create annotated tag v1.3.0 locally? [y/N] y
Successfully created tag v1.3.0.
```

### 3. Pipeline Automation (`--tag-only`)
```bash
# Read the recommendation without creating or pushing any tag.
TAG=$(git suggest-version --tag-only)
printf '%s\n' "$TAG"
```

For automated local tag creation, use `git suggest-version --yes`. It creates an annotated tag only when a bump is recommended. Push an explicitly reviewed tag separately.

### 4. Structured Output (`--json`)
```bash
$ git suggest-version --json
{"status":"ok","current":"v1.2.3","suggested":"v1.3.0","bump":"minor","reason":"Found new feature -> a1b2c3d feat(auth): add token refresh"}
```

---

## Releases

Use `git suggest-version --version` (or `-V`) to identify the installed executable. Release assets report their exact release tag; unbuilt source checkouts report `development`. This is independent of the repository being analyzed.

Releases are driven by manually created and pushed stable SemVer tags. The release workflow validates the tag, runs Linux and macOS tests, race checks, vet and the 100% Go statement coverage gate, then publishes four native binaries (Linux/macOS, amd64/arm64), release notes and SHA256SUMS. Pushing or merging to main does not create a tag or publish a release.

To prepare a release locally:

```bash
git suggest-version
git suggest-version --yes
# After reviewing the local tag, explicitly push that tag only:
git push origin vX.Y.Z
```

Download the native binaries, release-notes.md and SHA256SUMS from the release page. Verify using sha256sum -c SHA256SUMS (Linux) or shasum -a 256 -c SHA256SUMS (macOS), with all listed files in the same directory.

---

## License

MIT License. Free to use, modify, and distribute across all your projects.

### Noninteractive tagging

Run `git suggest-version --yes` (or `-y`) to create the suggested annotated tag locally without a confirmation prompt. No tag is pushed automatically. With `--json` or `--tag-only`, confirmation goes to stderr, leaving stdout machine-readable.

### Terminal colors

Human-readable output uses ANSI colors only when stdout is a terminal and TERM is not dumb. Set NO_COLOR to a nonempty value or pass --no-color to disable. Redirected output, JSON and tag-only output remain plain text.

CI runs the full Go test suite and coverage gate on Ubuntu and macOS. The [Homebrew tap](https://github.com/dwightmulcahy/homebrew-tap) separately validates generated formula installation and smoke tests on macOS and Linux.
