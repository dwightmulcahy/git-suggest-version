// Package history retrieves Git metadata without invoking a shell.
package history

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/dwightmulcahy/git-suggest-version/internal/semver"
)

// Runner allows callers to supply an isolated repository or test double.
type Runner func(args ...string) (string, error)

func Git(dir string) Runner {
	return func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		return string(out), err
	}
}

type State struct {
	Current string
	Exact bool
	Commits bool
	Subjects string
	Bodies string
}

func highest(tags string) string {
	best := ""
	var version semver.Version
	for _, tag := range strings.Split(tags, "\n") {
		v, err := semver.Parse(tag)
		if err != nil {
			continue
		}
		if best == "" || v.Compare(version) > 0 {
			best, version = tag, v
		}
	}
	return best
}

// Inspect preserves tagged HEAD priority and the v0.0.0 baseline.
func Inspect(run Runner) (State, error) {
	state := State{Current: "v0.0.0"}
	if _, err := run("rev-parse", "--git-dir"); err != nil {
		return state, fmt.Errorf("not a Git repository: %w", err)
	}
	if _, err := run("rev-parse", "--verify", "HEAD"); err != nil {
		// A symbolic HEAD without a commit is an unborn branch.
		if _, symbolicErr := run("symbolic-ref", "-q", "HEAD"); symbolicErr == nil {
			return state, nil
		}
		return state, fmt.Errorf("cannot resolve HEAD: %w", err)
	}
	tags, err := run("tag", "--points-at", "HEAD")
	if err != nil {
		return state, fmt.Errorf("read HEAD tags: %w", err)
	}
	if tag := highest(tags); tag != "" {
		state.Current, state.Exact = tag, true
		return state, nil
	}
	tags, err = run("tag", "--merged", "HEAD")
	if err != nil {
		return state, fmt.Errorf("read reachable tags: %w", err)
	}
	rangeArg := "HEAD"
	if tag := highest(tags); tag != "" {
		state.Current = tag
		rangeArg = "refs/tags/" + tag + "..HEAD"
	}
	state.Subjects, err = run("log", rangeArg, "--oneline")
	if err != nil {
		return state, fmt.Errorf("read commit subjects: %w", err)
	}
	state.Commits = strings.TrimSpace(state.Subjects) != ""
	if !state.Commits {
		return state, nil
	}
	state.Bodies, err = run("log", rangeArg)
	if err != nil {
		return state, fmt.Errorf("read commit bodies: %w", err)
	}
	return state, nil
}

// CreateTag creates an annotated local tag; Git itself rejects existing tags.
func CreateTag(run Runner, tag, reason string) error {
	if _, err := semver.Parse(tag); err != nil {
		return errors.New("invalid tag")
	}
	if _, err := run("tag", "-a", "-m", "Release "+tag+" ("+reason+")", "--", tag); err != nil {
		return fmt.Errorf("create local tag: %w", err)
	}
	return nil
}
