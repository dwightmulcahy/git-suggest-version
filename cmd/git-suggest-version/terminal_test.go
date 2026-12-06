package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTerminalRegression(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "git-suggest-version")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	script, err := exec.LookPath("script")
	if err != nil {
		t.Fatal(err)
	}
	dir, git := regressionRepo(t)
	git("commit", "--allow-empty", "-qm", "feat: new")
	run := func(term, noColor string, args ...string) string {
		t.Helper()
		// util-linux and BSD script expose different command interfaces.
		var argv []string
		if runtime.GOOS == "darwin" {
			argv = append([]string{"-q", "/dev/null", binary}, args...)
		} else {
			quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
			command := quote(binary)
			for _, arg := range args {
				command += " " + quote(arg)
			}
			argv = []string{"-q", "-e", "-c", command, "/dev/null"}
		}
		cmd := exec.Command(script, argv...)
		cmd.Dir = dir
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "TERM=") && !strings.HasPrefix(entry, "NO_COLOR=") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "TERM="+term)
		if noColor != "" {
			cmd.Env = append(cmd.Env, "NO_COLOR="+noColor)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("PTY: %v: %s", err, out)
		}
		// BSD script emits the stdin EOF (Ctrl-D) and a two-character
		// backspace echo before the child command's output.  Strip only
		// this known PTY harness artifact; keep the tool output unmodified.
		output := strings.ReplaceAll(string(out), "\r\n", "\n")
		if runtime.GOOS == "darwin" {
			output = strings.TrimPrefix(output, "^D\b\b")
			output = strings.TrimPrefix(output, "\x04\b\b")
		}
		return strings.TrimSpace(output)
	}
	out := run("xterm", "")
	for _, want := range []string{"\x1b[32m", "\x1b[33m", "v1.3.0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %q", want, out)
		}
	}
	for _, out := range []string{run("xterm", "", "--no-color"), run("xterm", "1"), run("dumb", "")} {
		if strings.Contains(out, "\x1b") {
			t.Fatalf("unexpected ANSI color: %q", out)
		}
	}
	if out := run("xterm", "", "--tag-only"); out != "v1.3.0" {
		t.Fatalf("tag-only: %q", out)
	}
	var data map[string]string
	if out := run("xterm", "", "--json"); json.Unmarshal([]byte(out), &data) != nil || data["suggested"] != "v1.3.0" {
		t.Fatalf("JSON: %q", out)
	}
	git("commit", "--allow-empty", "-qm", "feat!: incompatible")
	if out := run("xterm", ""); !strings.Contains(out, "\x1b[31m") {
		t.Fatalf("missing major color: %q", out)
	}
	cmd := exec.Command(binary)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil || strings.Contains(string(out), "\x1b") {
		t.Fatalf("redirected output: %v: %q", err, out)
	}
}
