package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/dwightmulcahy/git-suggest-version/internal/cli"
	"github.com/dwightmulcahy/git-suggest-version/internal/history"
)

func TestRepositoryRegression(t *testing.T) {
	for _, tc := range []struct {
		name string
		setup [][]string
		args []string
		want string
	}{
		{"already tagged", nil, []string{"--tag-only"}, "v1.2.3"},
		{"minor", [][]string{{"commit","--allow-empty","-qm","feat: new"}}, []string{"--tag-only"}, "v1.3.0"},
		{"patch", [][]string{{"commit","--allow-empty","-qm","fix: bug"}}, []string{"--tag-only"}, "v1.2.4"},
		{"major", [][]string{{"commit","--allow-empty","-qm","feat(api)!: change"}}, []string{"--tag-only"}, "v2.0.0"},
		{"breaking footer", [][]string{{"commit","--allow-empty","-qm","chore: change","-m","BREAKING CHANGE: incompatible"}}, []string{"--tag-only"}, "v2.0.0"},
		{"maintenance", [][]string{{"commit","--allow-empty","-qm","docs: update"}}, []string{"--tag-only"}, "v1.2.4"},
		{"initial release", [][]string{{"tag","-d","v1.2.3"}}, []string{"--tag-only"}, "v0.1.0"},
		{"unprefixed", [][]string{{"tag","-d","v1.2.3"},{"tag","1.2.3"},{"commit","--allow-empty","-qm","fix: bug"}}, []string{"--tag-only"}, "1.2.4"},
		{"invalid tag", [][]string{{"tag","-d","v1.2.3"},{"tag","invalid"},{"commit","--allow-empty","-qm","fix: bug"}}, []string{"--tag-only"}, "v0.1.0"},
		{"empty repository", [][]string{{"checkout","--orphan","empty"}}, []string{"--tag-only"}, "v0.0.0"},
		{"mixed prefix", [][]string{{"tag","10.0.0"},{"commit","--allow-empty","-qm","fix: local"}}, []string{"--tag-only"}, "10.0.1"},
		{"nonversion head", [][]string{{"commit","--allow-empty","-qm","fix: local"},{"tag","snapshot"}}, []string{"--tag-only"}, "v1.2.4"},
		{"manual initial patch", [][]string{{"tag","-d","v1.2.3"}}, []string{"--patch","--tag-only"}, "v0.0.1"},
		{"manual major", [][]string{{"commit","--allow-empty","-qm","fix: bug"}}, []string{"--major","--tag-only"}, "v2.0.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, git := regressionRepo(t)
			for _, args := range tc.setup {
				git(args...)
			}
			before := git("tag")
			var out, stderr bytes.Buffer
			code := cli.Run(tc.args, cli.Environment{In:strings.NewReader(""),Out:&out,Err:&stderr,Git:history.Git(dir)})
			if code != 0 || strings.TrimSpace(out.String()) != tc.want {
				t.Fatalf("code=%d stdout=%q stderr=%q want=%q",code,out.String(),stderr.String(),tc.want)
			}
			if after := git("tag"); after != before {
				t.Fatalf("unexpected tag mutation: %q -> %q",before,after)
			}
		})
	}
}

func regressionRepo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git",args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s",args,err,out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init","-q")
	git("config","user.name","Test")
	git("config","user.email","test@example.invalid")
	git("config","commit.gpgsign","false")
	git("config","tag.gpgsign","false")
	git("commit","--allow-empty","-qm","chore: initial")
	git("tag","v1.2.3")
	return dir,git
}

func TestRepositoryJSONAndTagCreation(t *testing.T) {
	dir, git := regressionRepo(t)
	git("commit","--allow-empty","-qm","fix: \"quoted\"")
	var out, stderr bytes.Buffer
	code := cli.Run([]string{"--yes","--json"},cli.Environment{In:strings.NewReader(""),Out:&out,Err:&stderr,Git:history.Git(dir)})
	var data map[string]string
	if code != 0 || json.Unmarshal(out.Bytes(),&data) != nil || data["suggested"] != "v1.2.4" || !strings.Contains(data["reason"],"\"quoted\"") {
		t.Fatalf("code=%d stdout=%q stderr=%q",code,out.String(),stderr.String())
	}
	if git("cat-file","-t","v1.2.4") != "tag" || git("rev-list","-n","1","v1.2.4") != git("rev-parse","HEAD") {
		t.Fatal("expected annotated tag at HEAD")
	}
}
