//go:build !windows

package terminal

import (
	"os"

	"golang.org/x/term"
)

func EnableConsole() (bool, func()) {
	interactive :=
		term.IsTerminal(int(os.Stdin.Fd())) &&
			term.IsTerminal(int(os.Stdout.Fd())) &&
			os.Getenv("TERM") != "dumb"

	return interactive, func() {}
}
