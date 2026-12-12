package terminal

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"

	"charm.land/glamour/v2"
	"golang.org/x/term"
)

var sgrPattern = regexp.MustCompile(
	`\x1b\[[0-9;:]*m`,
)

func stripControls(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) &&
			r != '\n' && r != '\t' {
			return -1
		}

		return r
	}, text)
}

func safeOutput(text string, allowColor bool) string {
	var result strings.Builder
	position := 0

	for _, match := range sgrPattern.FindAllStringIndex(text, -1) {
		result.WriteString(
			stripControls(text[position:match[0]]),
		)

		if allowColor {
			result.WriteString(text[match[0]:match[1]])
		}

		position = match[1]
	}

	result.WriteString(stripControls(text[position:]))

	return result.String()
}

func PrintAnswer(answer string, theme string) {
	answer = stripControls(answer)

	width, _, err := term.GetSize(
		int(os.Stdout.Fd()),
	)

	if err != nil || width <= 0 {
		width = 80
	}

	if width > 100 {
		width = 100
	}

	if width < 20 {
		width = 20
	}

	isTerminal := term.IsTerminal(
		int(os.Stdout.Fd()),
	)

	if !isTerminal || os.Getenv("NO_COLOR") != "" {
		theme = "ascii"
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyle(theme)),
		glamour.WithWordWrap(width),
	)

	if err != nil {
		fmt.Println(answer)
		return
	}

	output, err := renderer.Render(answer)

	if err != nil {
		fmt.Println(answer)
		return
	}

	allowColor := isTerminal && theme != "ascii"

	fmt.Println(
		safeOutput(output, allowColor),
	)
}

func PrintChunk(text string) {
	fmt.Print(stripControls(text))
}
