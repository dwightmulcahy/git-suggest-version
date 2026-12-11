package main

import (
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

func TestHistoricalTerminalParity(t *testing.T) {
 tmp := t.TempDir()
 native := filepath.Join(tmp, "native")
 legacy := filepath.Join(tmp, "legacy")
 out, err := exec.Command("git", "show", "288ed49c1d822730d48a9917544f6a4a8a382a7a:git-suggest-version").Output()
 if err != nil { t.Skipf("historical baseline unavailable: %v", err) }
 if err := os.WriteFile(legacy, out, 0700); err != nil { t.Fatal(err) }
 if out, err := exec.Command("go", "build", "-o", native, ".").CombinedOutput(); err != nil { t.Fatalf("build: %v: %s", err, out) }
 dir, git := regressionRepo(t)
 git("commit", "--allow-empty", "-qm", "feat: new")
 run := func(bin string, args ...string) string {
  t.Helper()
  argv := []string{"-q", "/dev/null", bin}
  if runtime.GOOS != "darwin" {
   quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
   command := quote(bin)
   for _, arg := range args { command += " " + quote(arg) }
   argv = []string{"-q", "-e", "-c", command, "/dev/null"}
  } else { argv = append(argv, args...) }
  cmd := exec.Command("script", argv...)
  cmd.Dir = dir
  for _, entry := range os.Environ() {
   if !strings.HasPrefix(entry, "TERM=") && !strings.HasPrefix(entry, "NO_COLOR=") { cmd.Env = append(cmd.Env, entry) }
  }
  cmd.Env = append(cmd.Env, "TERM=xterm")
  out, err := cmd.CombinedOutput()
  if err != nil { t.Fatalf("PTY: %v: %s", err, out) }
  s := strings.ReplaceAll(string(out), "\r\n", "\n")
  s = strings.TrimPrefix(s, "^D\b\b")
  s = strings.TrimPrefix(s, "\x04\b\b")
  return strings.TrimSpace(s)
 }
 compare := func(args ...string) {
  t.Helper()
  old, current := run(legacy, args...), run(native, args...)
  if old != current { t.Fatalf("terminal %v: historical %q, native %q", args, old, current) }
 }
 compare()
 compare("--no-color")
 compare("--tag-only")
 compare("--json")
 git("commit", "--allow-empty", "-qm", "feat!: incompatible")
 compare()
}
