package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/dwightmulcahy/git-suggest-version/internal/history"
	"github.com/dwightmulcahy/git-suggest-version/internal/semver"
)

// renderReleaseNotes mirrors the source-independent stable-tag selection rules.
// Exercise the same Git calls that the release-notes script uses, without Python.
func renderReleaseNotes(run history.Runner, tag string) (string, error) {
	if _, err := semver.Parse(tag); err != nil { return "", fmt.Errorf("Expected a stable SemVer tag") }
	commit, err := run("rev-parse", "--verify", "refs/tags/"+tag+"^{commit}")
	if err != nil { return "", err }
	commit = strings.TrimSpace(commit)
	tags, err := run("tag", "--merged", commit)
	if err != nil { return "", err }
	var best semver.Version
	previous := ""
	for _, candidate := range strings.Fields(tags) {
		v, err := semver.Parse(candidate)
		if err != nil { continue }
		at, err := run("rev-parse", "--verify", "refs/tags/"+candidate+"^{commit}")
		if err != nil { return "", err }
		if strings.TrimSpace(at) == commit { continue }
		if previous == "" || v.Compare(best) > 0 { previous, best = candidate, v }
	}
	target := commit
	if previous != "" { target = "refs/tags/"+previous+".."+commit }
	log, err := run("log", "--format=- %s (%h)", target)
	if err != nil { return "", err }
	return "## Changes\n\n"+strings.TrimSpace(log)+"\n", nil
}

func TestNativeReleaseNotesRegression(t *testing.T) {
	for _, scenario := range []string{"first release","incremental release","unreachable and unstable tags","invalid release tag","missing tag","numeric versions and aliases"} {
		t.Run(scenario, func(t *testing.T) {
			dir, git := regressionRepo(t)
			run := history.Git(dir)
			check := func(tag string, contains, excludes []string, expectError bool) {
				t.Helper()
				notes, err := renderReleaseNotes(run, tag)
				if (err != nil) != expectError { t.Fatalf("render %q error=%v", tag, err) }
				if expectError { return }
				if !strings.HasPrefix(notes, "## Changes\n\n") { t.Fatalf("invalid header %q", notes) }
				for _, s := range contains { if !strings.Contains(notes,s) { t.Fatalf("missing %q in %q",s,notes) } }
				for _, s := range excludes { if strings.Contains(notes,s) { t.Fatalf("unexpected %q in %q",s,notes) } }
			}
			switch scenario {
			case "first release":
				git("tag", "-d", "v1.2.3")
				git("tag", "v0.1.0")
				check("v0.1.0",[]string{"chore: initial"},nil,false)
			case "incremental release":
				git("tag", "-d","v1.2.3")
				git("tag", "1.2.3")
				git("commit","--allow-empty","-qm","feat: new")
				git("tag","v1.3.0")
				git("tag","1.3.0")
				check("v1.3.0",[]string{"feat: new"},[]string{"chore: initial"},false)
			case "unreachable and unstable tags":
				git("tag", "-d", "v1.2.3")
				git("tag","v1.0.0")
				base := git("rev-parse","HEAD")
				git("checkout","-b","other")
				git("commit","--allow-empty","-qm","feat: unrelated")
				git("tag","v99.0.0")
				git("checkout","--detach",base)
				git("commit","--allow-empty","-qm","fix: local")
				git("tag","v1.1.0-rc.1")
				git("tag","v01.0.0")
				git("commit","--allow-empty","-qm","fix: release")
				git("tag","v1.1.0")
				check("v1.1.0",[]string{"fix: local","fix: release"},[]string{"feat: unrelated"},false)
			case "invalid release tag":
				git("tag","v1.0.0-rc.1")
				check("v1.0.0-rc.1",nil,nil,true)
			case "missing tag":
				check("v8.8.8",nil,nil,true)
			case "numeric versions and aliases":
				git("tag", "-d", "v1.2.3")
				git("tag","v1.2.0")
				git("tag","1.2.0")
				git("commit","--allow-empty","-qm","fix: next")
				git("tag","v1.10.0")
				git("tag","v9.0.0-rc.1")
				git("commit","--allow-empty","-qm","feat: release")
				git("tag","-a","v2.0.0","-m","release")
				git("tag","2.0.0")
				check("v2.0.0",[]string{"feat: release"},[]string{"fix: next","chore: initial"},false)
			}
		})
	}
}

func TestNativeReleaseNotesStableTagValidation(t *testing.T) {
	for _, tag := range []string{"v1.0.0-rc.1","v01.2.3","v8.8.8-rc","nope"} {
		if _, err := renderReleaseNotes(func(...string)(string,error){ return "",fmt.Errorf("should not run git") },tag); err == nil { t.Errorf("accepted %q",tag) }
	}
}

// Compile-time test that binary-independent release-note rendering works with
// buffered output just as the file-writing release stage expects.
func TestNativeReleaseNotesOutput(t *testing.T) {
	dir, _ := regressionRepo(t)
	var buffer bytes.Buffer
	notes, err := renderReleaseNotes(history.Git(dir),"v1.2.3")
	if err != nil { t.Fatal(err) }
	buffer.WriteString(notes)
	if !strings.Contains(buffer.String(),"## Changes") { t.Fatal("missing release notes") }
}
