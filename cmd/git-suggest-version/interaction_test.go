package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dwightmulcahy/git-suggest-version/internal/cli"
	"github.com/dwightmulcahy/git-suggest-version/internal/history"
)

func TestInteractionRegression(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		answer, stdout, stderr, tag string
		code int
	}{
		{"confirm", []string{"-c"}, "y", "Successfully created", "", "v1.2.4", 0},
		{"decline", []string{"--create"}, "n", "Skipped", "", "", 0},
		{"EOF", []string{"-c"}, "", "Skipped", "", "", 0},
		{"default", nil, "", "v1.2.4", "", "", 0},
		{"yes", []string{"-y"}, "", "v1.2.4", "Successfully created", "v1.2.4", 0},
		{"yes tag only", []string{"--yes","--tag-only"}, "", "v1.2.4", "Successfully created", "v1.2.4", 0},
		{"machine create", []string{"-c","--tag-only"}, "", "v1.2.4", "", "", 0},
		{"manual interactive", []string{"--minor","-c"}, "y", "Successfully created", "", "v1.3.0", 0},
		{"unknown", []string{"--unknown"}, "", "", "Unknown argument", "", 1},
		{"conflict major minor", []string{"-M","--minor","--yes"}, "", "", "mutually exclusive", "", 1},
		{"conflict patch major", []string{"--patch","-M","--yes"}, "", "", "mutually exclusive", "", 1},
		{"conflict minor patch", []string{"-m","-p","--yes"}, "", "", "mutually exclusive", "", 1},
		{"duplicate override", []string{"--minor","-m","--tag-only"}, "", "v1.3.0", "", "", 0},
		{"help", []string{"--help"}, "", "Usage:", "", "", 0},
		{"short help", []string{"-h"}, "", "Usage:", "", "", 0},
	} {
		t.Run(tc.name,func(t *testing.T){
			dir,git:=regressionRepo(t)
			git("commit","--allow-empty","-qm","fix: bug")
			var out,err bytes.Buffer
			code:=cli.Run(tc.args,cli.Environment{In:strings.NewReader(tc.answer),Out:&out,Err:&err,Git:history.Git(dir)})
			if code!=tc.code || !strings.Contains(out.String(),tc.stdout) || !strings.Contains(err.String(),tc.stderr) || (tc.code!=0 && out.Len()!=0) {
				t.Fatalf("code=%d stdout=%q stderr=%q",code,out.String(),err.String())
			}
			if tc.tag=="" {
				if git("tag")!="v1.2.3" {t.Fatal("unexpected tag creation")}
			} else if git("cat-file","-t",tc.tag)!="tag" || git("rev-list","-n","1",tc.tag)!=git("rev-parse","HEAD") {
				t.Fatal("expected annotated tag at HEAD")
			}
		})
	}
}

func TestManualOverrideRegression(t *testing.T) {
	dir,git:=regressionRepo(t)
	git("commit","--allow-empty","-qm","feat!: incompatible")
	for _,tc:=range []struct{flag,bump,want string}{
		{"--major","major","v2.0.0"},{"-M","major","v2.0.0"},
		{"--minor","minor","v1.3.0"},{"-m","minor","v1.3.0"},
		{"--patch","patch","v1.2.4"},{"-p","patch","v1.2.4"},
	}{
		t.Run(tc.flag,func(t *testing.T){
			var out,err bytes.Buffer
			code:=cli.Run([]string{tc.flag,"--json"},cli.Environment{In:strings.NewReader(""),Out:&out,Err:&err,Git:history.Git(dir)})
			var data map[string]string
			if code!=0 || json.Unmarshal(out.Bytes(),&data)!=nil || data["bump"]!=tc.bump || data["suggested"]!=tc.want || data["reason"]!="Manual override: "+tc.bump+" bump requested." {
				t.Fatalf("code=%d stdout=%q stderr=%q",code,out.String(),err.String())
			}
		})
	}
	if git("tag")!="v1.2.3" {t.Fatal("unexpected tag creation")}
}

func TestLegacyTaggingParity(t *testing.T) {
	t.Run("manual yes JSON", func(t *testing.T) {
		dir, git := regressionRepo(t)
		git("commit", "--allow-empty", "-qm", "fix: bug")
		var out, stderr bytes.Buffer
		code := cli.Run([]string{"--minor", "--yes", "--json"}, cli.Environment{In: strings.NewReader(""), Out: &out, Err: &stderr, Git: history.Git(dir)})
		var data map[string]string
		if code != 0 || json.Unmarshal(out.Bytes(), &data) != nil || data["suggested"] != "v1.3.0" || !strings.Contains(stderr.String(), "Successfully created") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
		}
		if git("cat-file", "-t", "v1.3.0") != "tag" || git("rev-list", "-n", "1", "v1.3.0") != git("rev-parse", "HEAD") {
			t.Fatal("expected annotated tag at HEAD")
		}
	})
	t.Run("manual interactive patch", func(t *testing.T) {
		dir, git := regressionRepo(t)
		git("commit", "--allow-empty", "-qm", "feat: new")
		var out, stderr bytes.Buffer
		code := cli.Run([]string{"--patch", "-c"}, cli.Environment{In: strings.NewReader("y"), Out: &out, Err: &stderr, Git: history.Git(dir)})
		if code != 0 || !strings.Contains(out.String(), "Successfully created") || git("cat-file", "-t", "v1.2.4") != "tag" {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
		}
	})
	t.Run("yes already tagged", func(t *testing.T) {
		dir, git := regressionRepo(t)
		var out, stderr bytes.Buffer
		code := cli.Run([]string{"--yes"}, cli.Environment{In: strings.NewReader(""), Out: &out, Err: &stderr, Git: history.Git(dir)})
		if code != 0 || git("tag") != "v1.2.3" {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
		}
	})
}
