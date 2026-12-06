package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dwightmulcahy/git-suggest-version/internal/cli"
	"github.com/dwightmulcahy/git-suggest-version/internal/history"
)

func TestNativeHistoryEdges(t *testing.T) {
	for _, name := range []string{"unreachable", "multiple", "quoted", "special", "manual tagged", "manual empty", "manual unprefixed"} {
		t.Run(name, func(t *testing.T) {
			dir, git := regressionRepo(t)
			run := func(args ...string) map[string]string {
				t.Helper()
				var out, stderr bytes.Buffer
				code := cli.Run(append(args, "--json"), cli.Environment{In: strings.NewReader(""), Out: &out, Err: &stderr, Git: history.Git(dir)})
				var data map[string]string
				if code != 0 || json.Unmarshal(out.Bytes(), &data) != nil {
					t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
				}
				return data
			}
			check := func(data map[string]string, key, want string) {
				t.Helper()
				if data[key] != want {
					t.Fatalf("%s=%q want %q", key, data[key], want)
				}
			}
			switch name {
			case "unreachable":
				original := git("rev-parse", "HEAD")
				git("checkout", "-b", "other")
				git("commit", "--allow-empty", "-qm", "feat: unrelated")
				git("tag", "v99.0.0")
				git("checkout", "--detach", original)
				git("commit", "--allow-empty", "-qm", "fix: local")
				check(run(), "suggested", "v1.2.4")
			case "multiple":
				for _, tag := range []string{"v1.9.0", "2.0.0", "v2.0.0", "v01.9.0", "v99.0.0-rc.1", "zzz"} {
					git("tag", tag)
				}
				check(run(), "suggested", "v2.0.0")
				git("commit", "--allow-empty", "-qm", "fix: local")
				check(run(), "suggested", "v2.0.1")
			case "quoted":
				git("tag", "-d", "v1.2.3")
				git("tag", "release\"quoted")
				data := run()
				check(data, "current", "v0.0.0")
				check(data, "suggested", "v0.1.0")
			case "special":
				git("commit", "--allow-empty", "-qm", "fix: \"quoted\" C:\\temp\\new\t café \x01 \x1b")
				check(run(), "reason", "Found fix -> "+git("log", "-1", "--oneline"))
			case "manual tagged":
				data := run("--major", "--yes")
				check(data, "status", "already_tagged")
				check(data, "suggested", "v1.2.3")
				if git("tag") != "v1.2.3" { t.Fatal("unexpected tag") }
			case "manual empty":
				git("checkout", "--orphan", "empty")
				check(run("--major", "--yes"), "status", "no_commits")
				if git("tag") != "v1.2.3" { t.Fatal("unexpected tag") }
			case "manual unprefixed":
				git("tag", "-d", "v1.2.3")
				git("tag", "1.2.3")
				git("commit", "--allow-empty", "-qm", "fix: bug")
				check(run("--major"), "suggested", "2.0.0")
			}
		})
	}
}
