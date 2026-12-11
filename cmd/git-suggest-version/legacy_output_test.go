package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dwightmulcahy/git-suggest-version/internal/cli"
	"github.com/dwightmulcahy/git-suggest-version/internal/history"
)

// Restore assertions from the pre-Go tests/test_cli.py, not just their
// version recommendations. All mutations are confined to temporary repos.
func TestLegacyOutputAssertions(t *testing.T) {
	for _, scenario := range []string{"already tagged", "empty repository", "minor", "manual major", "default read only", "manual initial patch"} {
		t.Run(scenario, func(t *testing.T) {
			dir, git := regressionRepo(t)
			run := func(args ...string) string {
				t.Helper()
				var out, stderr bytes.Buffer
				code := cli.Run(args, cli.Environment{In: strings.NewReader(""), Out: &out, Err: &stderr, Git: history.Git(dir)})
				if code != 0 || stderr.Len() != 0 {
					t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
				}
				return strings.TrimSpace(out.String())
			}
			contains := func(got, want string) {
				t.Helper()
				if !strings.Contains(got, want) {
					t.Fatalf("output %q missing %q", got, want)
				}
			}
			status := func(want string) {
				t.Helper()
				var data map[string]string
				if err := json.Unmarshal([]byte(run("--json")), &data); err != nil || data["status"] != want {
					t.Fatalf("JSON status=%v error=%v", data, err)
				}
			}
			switch scenario {
			case "already tagged":
				status("already_tagged")
				contains(run(), "already tagged")
				run("-c")
			case "empty repository":
				git("checkout", "--orphan", "empty")
				status("no_commits")
				contains(run(), "No new commits")
			case "minor":
				git("commit", "--allow-empty", "-qm", "feat: new")
				contains(run(), "minor bump")
			case "manual major":
				git("commit", "--allow-empty", "-qm", "fix: bug")
				contains(run("--major"), "v2.0.0 (major bump)")
			case "default read only":
				git("commit", "--allow-empty", "-qm", "fix: bug")
				run()
				run("--json")
				run("--tag-only")
			case "manual initial patch":
				git("tag", "-d", "v1.2.3")
				if got := run("--patch", "--tag-only"); got != "v0.0.1" {
					t.Fatalf("manual patch=%q", got)
				}
				if got := run("--tag-only"); got != "v0.1.0" {
					t.Fatalf("automatic initial=%q", got)
				}
				if git("tag") != "" {
					t.Fatal("unexpected tag")
				}
				return
			}
			if git("tag") != "v1.2.3" {
				t.Fatal("unexpected tag mutation")
			}
		})
	}
}
