package terminal

import (
	"fmt"
	"os"
	"strings"
)

const logo = `
  ██████╗ ██╗ ██████╗  █████╗
 ██╔════╝ ██║██╔════╝ ██╔══██╗
 ██║  ███╗██║██║  ███╗███████║
 ██║   ██║██║██║   ██║██╔══██║
 ╚██████╔╝██║╚██████╔╝██║  ██║
  ╚═════╝ ╚═╝ ╚═════╝ ╚═╝  ╚═╝
`

const (
	Green = "\033[32m"
	Cyan  = "\033[36m"
	Reset = "\033[0m"
	Bold  = "\033[1m"
)

func ColorEnabled(ansi bool, theme string) bool {
	return ansi &&
		theme != "ascii" &&
		os.Getenv("NO_COLOR") == ""
}

func Paint(text, color string, enabled bool) string {
	if !enabled {
		return text
	}

	return color + text + Reset
}

func PrintBanner(version string, colored bool) {
	fmt.Println(
		Paint(logo, Green+Bold, colored),
	)

	fmt.Println(" G I G A   P O R T A B L E")
	fmt.Println(" Terminal AI Client · v" + version)
	fmt.Println()
	fmt.Println(strings.Repeat("─", 42))
	fmt.Println()
}

func Clear(ansi bool) {
	if ansi {
		fmt.Print("\033[2J\033[H")
	} else {
		fmt.Println(strings.Repeat("\n", 30))
	}
}
