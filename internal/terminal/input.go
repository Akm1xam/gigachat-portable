package terminal

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

var commands = []string{
	"/help",
	"/new",
	"/exit",
	"/quit",
	"/status",
	"/settings",
	"/clear",
	"/models",
	"/model",
	"/mode",
	"/save",
	"/load",
	"/chats",
	"/delete",
	"/export",
	"/file",
	"/history",
	"/usage",
	"/context",
	"/usage-reset",
	"/compact",
	"/budget",
	"/multi",
	"/about",
}

type Input struct {
	editor  *term.Terminal
	scanner *bufio.Scanner
}

type terminalIO struct {
	io.Reader
	io.Writer
}

func NewInput(interactive bool) *Input {
	if !interactive {
		scanner := bufio.NewScanner(os.Stdin)

		scanner.Buffer(
			make([]byte, 4096),
			1024*1024,
		)

		return &Input{scanner: scanner}
	}

	editor := term.NewTerminal(
		terminalIO{
			Reader: os.Stdin,
			Writer: os.Stdout,
		},
		"Вы > ",
	)

	editor.AutoCompleteCallback = completeCommand

	return &Input{editor: editor}
}

func completeCommand(
	line string,
	pos int,
	key rune,
) (string, int, bool) {

	if key != '\t' ||
		pos != len(line) ||
		!strings.HasPrefix(line, "/") {
		return line, pos, false
	}

	var matches []string

	for _, command := range commands {
		if strings.HasPrefix(command, line) {
			matches = append(matches, command)
		}
	}

	if len(matches) == 1 {
		result := matches[0] + " "
		return result, len(result), true
	}

	return line, pos, false
}

func (i *Input) ReadLine(prompt string) (string, error) {
	if i.editor == nil {
		fmt.Print(prompt)

		if i.scanner.Scan() {
			return i.scanner.Text(), nil
		}

		if err := i.scanner.Err(); err != nil {
			return "", err
		}

		return "", io.EOF
	}

	fd := int(os.Stdin.Fd())

	state, err := term.MakeRaw(fd)

	if err != nil {
		return "", err
	}

	defer term.Restore(fd, state)

	width, height, err := term.GetSize(
		int(os.Stdout.Fd()),
	)

	if err == nil && width > 0 && height > 0 {
		i.editor.SetSize(width, height)
	}

	i.editor.SetPrompt(prompt)

	return i.editor.ReadLine()
}

func (i *Input) ReadMultiline() (string, error) {
	fmt.Println()
	fmt.Println("Режим многострочного ввода.")
	fmt.Println("/send — отправить текст")
	fmt.Println("/cancel — отменить ввод")
	fmt.Println()

	var lines []string

	for {
		line, err := i.ReadLine("... ")

		if err != nil && err != term.ErrPasteIndicator {
			return "", err
		}

		switch strings.TrimSpace(line) {
		case "/send":
			return strings.Join(lines, "\n"), nil

		case "/cancel":
			return "", nil
		}

		lines = append(lines, line)
	}
}
