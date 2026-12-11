# Go migration acceptance audit

The [native command](../cmd/git-suggest-version/main.go) uses standard-library packages and Git. The historical Bash CLI and Python generator are retrieved from commit `288ed49c1d822730d48a9917544f6a4a8a382a7a` only for comparisons. See [reproduction instructions](go-migration.md).

## Evidence

- **Regression mapping.** All 39 CLI and five release-note method names in the historical tree have entries in the [matrix](legacy-regression-matrix.md). Every referenced Go test exists.
- **CLI.** Native tests cover help, version, unknown flags, output modes, overrides and tag creation. The historical shell harness compares exit status, stdout and stderr for selected cases including tagged HEAD, empty history, unreachable and unstable tags, mixed prefixes, quoted JSON, breaking changes, manual bumps, decline and EOF. It checks that version reporting leaves tags unchanged.
- **Tagging.** Five additional comparisons check interactive acceptance and automatic creation in isolated repositories. They compare both streams, annotated tag type, target and message. Machine output remains separate from automatic confirmation.
- **Terminal.** [PR #46](https://github.com/dwightmulcahy/git-suggest-version/pull/46) compares minor and major ANSI output, disabled color, tag-only and JSON under a pseudo-terminal. It normalizes CRLF, leading terminal EOF artifacts and outer whitespace.
- **Release notes.** The [isolated audit](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48791853991) compares three successful outputs exactly, including history with unreachable and unstable tags. Invalid and missing tags must fail with empty stdout and nonempty stderr. Diagnostic wording and exact error codes can differ. Only this comparison invokes Python.
- **Distribution.** The [v0.5.1 audit](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48791536749) verified published checksums, Homebrew installation, formula tests and a patch recommendation on Linux and macOS. The [tap formula](https://github.com/dwightmulcahy/homebrew-tap/blob/c8666aaef6a8b755ed4b989787dac71f3ff952db/Formula/git-suggest-version.rb) matches all four names from [GITTOOL.yaml](../GITTOOL.yaml). The manifest and build script are unchanged since v0.5.1.

## Scope and differences

Go increments arbitrarily large SemVer components without Bash integer overflow. The native TestBump covers this boundary. Source builds default to `development` and release builds embed their tag.

Statement coverage measures execution. It cannot establish equivalence for every input, terminal or Git configuration. These retrospective checks do not establish pre-cutover verification. Published installation evidence applies to v0.5.1 only.

## Integration

PR #46 merged after [CI](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48802771765) and [artifact checks](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48802771807) passed on `44eb7070e8eca3681534f1a58925b53f2a214e1d`. Linux and macOS passed vet, race detection, the historical suites and 100.0% statement coverage. The build verified SHA256SUMS for Linux and Darwin on AMD64 and ARM64. Native smoke tests ran on Linux AMD64 and Darwin ARM64.

The integrated tree at [61df27c](https://github.com/dwightmulcahy/git-suggest-version/commit/61df27c6dc6b5792635bdb4d0028efc5ae0ec723) matches the tested PR tree. Its [main CI](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48803973391) and [main artifact run](https://github.com/dwightmulcahy/git-suggest-version/actions/runs/48803973387) cover the implementation. No other implementation PR remained open after integration.

For any subsequent documentation merge, verify both push workflows on that merge SHA in [Actions](https://github.com/dwightmulcahy/git-suggest-version/actions?query=branch%3Amain+event%3Apush). Release publication is a separate manual decision.
