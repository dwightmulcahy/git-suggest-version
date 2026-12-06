package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExecutableVersionRegression(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "git-suggest-version")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	for _, args := range [][]string{{"--version"}, {"-V"}, {"--yes", "--version"}} {
		cmd := exec.Command(binary, args...)
		cmd.Dir = t.TempDir()
		out, err := cmd.Output()
		if err != nil || string(out) != "git-suggest-version development\n" {
			t.Fatalf("version %v: %v: %q", args, err, out)
		}
	}
}
