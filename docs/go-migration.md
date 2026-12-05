# Go migration

Keep the Bash executable and existing tests/release workflow until behavioral parity is proven. Use Go 1.23+ and standard library where practical, matching git-unreleased. Separate PRs: foundation and SemVer; Git/history and commit analysis; CLI/output/tagging; parity and coverage; native artifacts and Homebrew compatibility; cutover and removal of legacy Bash/Python; final audit. No tag or release publication without explicit authorization.

Acceptance: existing flags and JSON schema; all 44 existing regression scenarios ported; explicit overrides and tagged HEAD/no-commit behavior; 100% core statement coverage, at least 95% overall (target 100%); Linux/macOS AMD64/ARM64 artifacts; no runtime dependency beyond Git; verified exact-head CI and final main. Check the tap's asset discovery before changing release format.
