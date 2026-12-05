// Package conventional recommends bumps from Conventional Commit messages.
package conventional

import (
	"regexp"
	"strings"
)

var (
	breaking = regexp.MustCompile(`BREAKING CHANGE:|^[a-f0-9]+ [a-z]+(\([^)]*\))?!:`)
	footer = regexp.MustCompile(`^\s*BREAKING CHANGE:`)
	feature = regexp.MustCompile(`^[a-f0-9]+ feat(\([^)]*\))?:`)
	fix = regexp.MustCompile(`^[a-f0-9]+ fix(\([^)]*\))?:`)
)

type Recommendation struct {
	Bump string
	Reason string
}

func first(text string, pattern *regexp.Regexp) string {
	for _, line := range strings.Split(text, "\n") {
		if pattern.MatchString(line) {
			return line
		}
	}
	return ""
}

// Analyze preserves the legacy priority and initial-version rule.
// Override is validated by the CLI before calling Analyze.
func Analyze(current, subjects, bodies, override string) Recommendation {
	if override != "" {
		return Recommendation{override, "Manual override: " + override + " bump requested."}
	}
	if line := first(subjects, breaking); line != "" {
		return Recommendation{"major", "Found breaking change -> " + line}
	}
	if first(bodies, footer) != "" {
		return Recommendation{"major", "Found BREAKING CHANGE footer in commit body."}
	}
	if line := first(subjects, feature); line != "" {
		return Recommendation{"minor", "Found new feature -> " + line}
	}
	if current == "v0.0.0" || current == "0.0.0" {
		return Recommendation{"minor", "Initial release baseline (no previous tags found)."}
	}
	if line := first(subjects, fix); line != "" {
		return Recommendation{"patch", "Found fix -> " + line}
	}
	return Recommendation{"patch", "Contains fixes, refactors, or general maintenance commits."}
}
