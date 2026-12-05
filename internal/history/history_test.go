package history

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

type step struct {
	args []string
	out string
	err error
}

func mock(t *testing.T, steps ...step) Runner {
	t.Helper()
	i := 0
	t.Cleanup(func() {
		if i != len(steps) {
			t.Errorf("used %d of %d calls", i, len(steps))
		}
	})
	return func(args ...string) (string, error) {
		t.Helper()
		if i >= len(steps) {
			t.Fatalf("unexpected call: %v", args)
		}
		s := steps[i]
		i++
		if !reflect.DeepEqual(args, s.args) {
			t.Fatalf("got %v, want %v", args, s.args)
		}
		return s.out, s.err
	}
}

func call(out string, args ...string) step { return step{args: args, out: out} }
func fail(args ...string) step { return step{args: args, err: errors.New("git failed")} }

func TestInspect(t *testing.T) {
	base := []step{call(".git", "rev-parse", "--git-dir"), call("abc", "rev-parse", "--verify", "HEAD")}
	for _, tc := range []struct {
		name string
		tail []step
		want State
		err string
	}{
		{"exact", []step{call("v1.0.0\nv2.0.0\n2.0.0\nsnapshot\n", "tag", "--points-at", "HEAD")}, State{Current:"v2.0.0", Exact:true}, ""},
		{"reachable", []step{call("snapshot", "tag", "--points-at", "HEAD"), call("v1.2.3\nv1.2.2\nv99.0.0-rc.1", "tag", "--merged", "HEAD"), call("abc fix: bug\n", "log", "refs/tags/v1.2.3..HEAD", "--oneline"), call("body", "log", "refs/tags/v1.2.3..HEAD")}, State{Current:"v1.2.3", Commits:true, Subjects:"abc fix: bug\n", Bodies:"body"}, ""},
		{"baseline", []step{call("", "tag", "--points-at", "HEAD"), call("invalid", "tag", "--merged", "HEAD"), call("abc feat: new", "log", "HEAD", "--oneline"), call("body", "log", "HEAD")}, State{Current:"v0.0.0", Commits:true, Subjects:"abc feat: new", Bodies:"body"}, ""},
		{"no commits", []step{call("", "tag", "--points-at", "HEAD"), call("", "tag", "--merged", "HEAD"), call("", "log", "HEAD", "--oneline")}, State{Current:"v0.0.0"}, ""},
		{"HEAD tags error", []step{fail("tag", "--points-at", "HEAD")}, State{}, "read HEAD tags"},
		{"reachable error", []step{call("", "tag", "--points-at", "HEAD"), fail("tag", "--merged", "HEAD")}, State{}, "read reachable tags"},
		{"subject error", []step{call("", "tag", "--points-at", "HEAD"), call("", "tag", "--merged", "HEAD"), fail("log", "HEAD", "--oneline")}, State{}, "read commit subjects"},
		{"body error", []step{call("", "tag", "--points-at", "HEAD"), call("", "tag", "--merged", "HEAD"), call("abc fix: bug", "log", "HEAD", "--oneline"), fail("log", "HEAD")}, State{}, "read commit bodies"},
	}{
		t.Run(tc.name, func(t *testing.T) {
			got, err := Inspect(mock(t, append(append([]step{}, base...), tc.tail...)...))
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("expected %s, got %v", tc.err, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %+v %v, want %+v", got, err, tc.want)
			}
		})
	}
}

func TestHeadErrors(t *testing.T) {
	if _, err := Inspect(mock(t, fail("rev-parse", "--git-dir"))); err == nil {
		t.Fatal("expected repository error")
	}
	base := []step{call(".git", "rev-parse", "--git-dir"), fail("rev-parse", "--verify", "HEAD")}
	got, err := Inspect(mock(t, append(append([]step{}, base...), call("refs/heads/main", "symbolic-ref", "-q", "HEAD"))...))
	if err != nil || got.Current != "v0.0.0" || got.Commits {
		t.Fatalf("unborn: %+v %v", got, err)
	}
	if _, err := Inspect(mock(t, append(base, fail("symbolic-ref", "-q", "HEAD"))...)); err == nil {
		t.Fatal("expected HEAD error")
	}
}

func TestCreateTag(t *testing.T) {
	if err := CreateTag(mock(t), "invalid", "reason"); err == nil {
		t.Fatal("accepted invalid tag")
	}
	args := []string{"tag","-a","-m","Release v1.2.3 (reason)","--","v1.2.3"}
	if err := CreateTag(mock(t, call("", args...)), "v1.2.3", "reason"); err != nil {
		t.Fatal(err)
	}
	if err := CreateTag(mock(t, fail(args...)), "v1.2.3", "reason"); err == nil {
		t.Fatal("expected tag error")
	}
}

func TestGitRunner(t *testing.T) {
	run := Git(t.TempDir())
	if out, err := run("--version"); err != nil || !strings.HasPrefix(out, "git version") {
		t.Fatalf("%q %v", out, err)
	}
}
