package conventional

import "testing"

func TestAnalyze(t *testing.T) {
	for _, tc := range []struct {
		name, current, subjects, bodies, override string
		want Recommendation
	}{
		{"maintenance", "v1.2.3", "abc docs: update", "", "", Recommendation{"patch", "Contains fixes, refactors, or general maintenance commits."}},
		{"fix", "v1.2.3", "abc fix(api): bug", "", "", Recommendation{"patch", "Found fix -> abc fix(api): bug"}},
		{"feature", "v1.2.3", "abc fix: bug\ndef feat(api): new", "", "", Recommendation{"minor", "Found new feature -> def feat(api): new"}},
		{"breaking scope", "v1.2.3", "abc feat: new\ndef feat(api)!: change", "", "", Recommendation{"major", "Found breaking change -> def feat(api)!: change"}},
		{"breaking summary", "v1.2.3", "abc BREAKING CHANGE: api", "", "", Recommendation{"major", "Found breaking change -> abc BREAKING CHANGE: api"}},
		{"breaking body", "v1.2.3", "abc feat: new", "commit abc\n    BREAKING CHANGE: api", "", Recommendation{"major", "Found BREAKING CHANGE footer in commit body."}},
		{"initial", "v0.0.0", "abc fix: bug", "", "", Recommendation{"minor", "Initial release baseline (no previous tags found)."}},
		{"initial unprefixed", "0.0.0", "abc docs: change", "", "", Recommendation{"minor", "Initial release baseline (no previous tags found)."}},
		{"override", "v0.0.0", "abc feat!: change", "", "patch", Recommendation{"patch", "Manual override: patch bump requested."}},
		{"override major", "v1.2.3", "abc fix: bug", "", "major", Recommendation{"major", "Manual override: major bump requested."}},
		{"override minor", "v1.2.3", "abc fix!: change", "", "minor", Recommendation{"minor", "Manual override: minor bump requested."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Analyze(tc.current, tc.subjects, tc.bodies, tc.override); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
