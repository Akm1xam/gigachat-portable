//go:build windows

package terminal

import (
	"os"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

func EnableConsole() (bool, func()) {
	noop := func() {}

	if !term.IsTerminal(int(os.Stdin.Fd())) ||
		!term.IsTerminal(int(os.Stdout.Fd())) {
		return false, noop
	}

	handle := windows.Handle(os.Stdout.Fd())

	var originalMode uint32

	err := windows.GetConsoleMode(
		handle,
		&originalMode,
	)

	if err != nil {
		return false, noop
	}

	mode := originalMode |
		windows.ENABLE_PROCESSED_OUTPUT |
		windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING

	if err := windows.SetConsoleMode(
		handle, mode,
	); err != nil {
		return false, noop
	}

	restore := func() {
		windows.SetConsoleMode(
			handle, originalMode,
		)
	}

	return true, restore
}
