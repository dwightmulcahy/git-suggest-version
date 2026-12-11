# Go migration

The native command lives in `cmd/git-suggest-version`. It uses the Go standard library and invokes Git directly. The [README](../README.md) covers installation and CLI usage. See the [regression matrix](legacy-regression-matrix.md) and [acceptance audit](migration-acceptance-audit.md) for the historical baseline and results.

## Reproduce the checks

Use a full clone on Linux or macOS with Go 1.23+, Git, Bash, make, the platform's `script` utility and a C compiler for race detection. Run from the repository root.

```sh
git cat-file -e 288ed49c1d822730d48a9917544f6a4a8a382a7a:git-suggest-version
make go-check
bash scripts/check_legacy_parity.sh
bash scripts/check_legacy_tagging.sh
```

The first command checks that the historical executable is available. A shallow checkout can skip the historical terminal test. CI fetches full history and requires vet, race tests and 100% statement coverage on both operating systems.

Only the separate historical comparison `bash scripts/check_legacy_release_notes.sh` needs Python 3. Release generation uses `scripts/release_notes.sh`. Neither script is part of the installed command.

The artifact workflow builds four candidates with a synthetic version and runs native smoke tests. It does not publish. Release tagging remains manual.
