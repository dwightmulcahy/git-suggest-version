package main

import (
	"os"
	"testing"
)

func TestTerminalRejectsNonTTY(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if terminal(r) || terminal(w) {
		t.Fatal("pipe detected as terminal")
	}
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if terminal(f) {
		t.Fatal("null device detected as terminal")
	}
}

func TestMain(t *testing.T) {
	oldArgs, oldExit := os.Args, exitProcess
	defer func() { os.Args, exitProcess = oldArgs, oldExit }()
	for _, tc := range []struct {
		arg string
		want int
	}{
		{"--version", 0},
		{"--help", 0},
		{"--invalid-option", 1},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			os.Args = []string{"git-suggest-version", tc.arg}
			got := -1
			exitProcess = func(code int) { got = code }
			main()
			if got != tc.want {
				t.Fatalf("exit = %d, want %d", got, tc.want)
			}
		})
	}
}
