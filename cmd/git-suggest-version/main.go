package main

import (
	"os"
	"syscall"
	"unsafe"

	"github.com/dwightmulcahy/git-suggest-version/internal/cli"
	"github.com/dwightmulcahy/git-suggest-version/internal/history"
)

var version = "development"
var exitProcess = os.Exit

func terminal(f *os.File) bool {
	var size [4]uint16
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&size)))
	return err == 0
}

func main() {
	exitProcess(cli.Run(os.Args[1:], cli.Environment{
		In: os.Stdin, Out: os.Stdout, Err: os.Stderr,
		Git: history.Git(""),
		Terminal: terminal(os.Stdout), InputTerminal: terminal(os.Stdin),
		NoColor: os.Getenv("NO_COLOR"), Term: os.Getenv("TERM"),
		Version: version,
	}))
}
