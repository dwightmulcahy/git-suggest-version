# Historical regression traceability

Baseline: [pre-Go tree](https://github.com/dwightmulcahy/git-suggest-version/tree/288ed49c1d822730d48a9917544f6a4a8a382a7a). It contains 39 CLI and five release-note test methods. The following maps each historical method to related native regression tests under `cmd/git-suggest-version`. This is source-level traceability, not a claim of identical assertions or executed differential parity.

| Historical test method | Native test |
| --- | --- |
| `test_tool_version` | TestExecutableVersionRegression |
| `test_help_and_unknown` | TestInteractionRegression |
| `test_create_yes` | TestInteractionRegression |
| `test_create_no` | TestInteractionRegression |
| `test_yes` | TestInteractionRegression |
| `test_yes_tag_only` | TestInteractionRegression |
| `test_eof` | TestInteractionRegression |
| `test_create_machine_output` | TestInteractionRegression |
| `test_manual_bump_conflict` | TestInteractionRegression |
| `test_already_tagged` | TestRepositoryRegression + TestLegacyOutputAssertions |
| `test_minor` | TestRepositoryRegression + TestLegacyOutputAssertions |
| `test_empty_repository` | TestRepositoryRegression + TestLegacyOutputAssertions |
| `test_manual_initial_patch` | TestRepositoryRegression + TestLegacyOutputAssertions |
| `test_manual_major_over_fix` | TestRepositoryRegression + TestLegacyOutputAssertions |
| `test_major` | TestRepositoryRegression |
| `test_breaking_footer` | TestRepositoryRegression |
| `test_maintenance` | TestRepositoryRegression |
| `test_initial_release` | TestRepositoryRegression |
| `test_unprefixed` | TestRepositoryRegression |
| `test_invalid_tag` | TestRepositoryRegression |
| `test_mixed_prefix_versions` | TestRepositoryRegression |
| `test_nonversion_head` | TestRepositoryRegression |
| `test_patch` | TestRepositoryJSONAndTagCreation |
| `test_yes_json` | TestRepositoryJSONAndTagCreation |
| `test_default_does_not_create` | TestLegacyOutputAssertions |
| `test_yes_already_tagged` | TestLegacyTaggingParity |
| `test_manual_yes_json` | TestLegacyTaggingParity |
| `test_manual_interactive_creation` | TestLegacyTaggingParity |
| `test_color_tty` | TestTerminalRegression |
| `test_major_color_tty` | TestTerminalRegression |
| `test_color_disabled` | TestTerminalRegression |
| `test_json_special_characters` | TestNativeHistoryEdges |
| `test_json_quoted_tag` | TestNativeHistoryEdges |
| `test_unreachable_tag` | TestNativeHistoryEdges |
| `test_multiple_tags` | TestNativeHistoryEdges |
| `test_manual_unprefixed` | TestNativeHistoryEdges |
| `test_manual_already_tagged` | TestNativeHistoryEdges |
| `test_manual_empty_repository` | TestNativeHistoryEdges |
| `test_manual_bump_overrides` | TestManualOverrideRegression |
| `test_first_release` | TestNativeReleaseNotesRegression |
| `test_incremental_release` | TestNativeReleaseNotesRegression |
| `test_unreachable_and_unstable_tags` | TestNativeReleaseNotesRegression |
| `test_invalid_release_tag` | TestNativeReleaseNotesRegression |
| `test_missing_tag` | TestNativeReleaseNotesRegression |

## Verification limits

See the [acceptance audit](migration-acceptance-audit.md) for executable comparisons, terminal normalization and release-note diagnostic limits. The mapping records related tests. It does not imply identical assertions or cover every combination of flags and history.
