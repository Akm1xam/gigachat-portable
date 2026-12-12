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
	AuthorName     = "Maksim / Akm1xam"
	AuthorGitHub   = "https://github.com/Akm1xam"
	AuthorTelegram = "@stma19"
)

const (
	Green = "\033[38;2;85;232;172m"
	Cyan  = "\033[38;2;121;184;255m"
	Gray  = "\033[38;2;139;148;158m"
	White = "\033[38;2;226;232;239m"
	Red   = "\033[38;2;255;123;114m"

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

	fmt.Println(
		Paint(
			" G I G A   P O R T A B L E",
			Bold,
			colored,
		),
	)

	fmt.Println(
		Paint(
			" Terminal AI Client · v"+version,
			Gray,
			colored,
		),
	)

	fmt.Println()

	printAuthorInfo(colored)

	fmt.Println()

	fmt.Println(
		Paint(
			strings.Repeat("─", 52),
			Gray,
			colored,
		),
	)

	fmt.Println()
}

func printAuthorInfo(colored bool) {
	fmt.Printf(
		" %s %s\n",
		Paint("Developer:", Gray, colored),
		Paint(AuthorName, Bold, colored),
	)

	fmt.Printf(
		" %s %s\n",
		Paint("GitHub:   ", Gray, colored),
		Paint(AuthorGitHub, Cyan, colored),
	)

	fmt.Printf(
		" %s %s\n",
		Paint("Telegram: ", Gray, colored),
		Paint(AuthorTelegram, Cyan, colored),
	)
}

func PrintAbout(version string, colored bool) {
	fmt.Println()

	fmt.Println(
		Paint(
			"ABOUT GIGA PORTABLE",
			Green+Bold,
			colored,
		),
	)

	fmt.Println(
		Paint(
			strings.Repeat("─", 52),
			Gray,
			colored,
		),
	)

	fmt.Println(" Version:    " + version)
	fmt.Println(" Language:   Go")
	fmt.Println(" Platforms:  Windows / macOS")
	fmt.Println(" Type:       Portable AI Client")

	fmt.Println()

	printAuthorInfo(colored)

	fmt.Println()

	fmt.Println(
		Paint(
			" Built with Go and GigaChat API.",
			Gray,
			colored,
		),
	)

	fmt.Println()
}

func Clear(ansi bool) {
	if ansi {
		fmt.Print("\033[2J\033[H")
	} else {
		fmt.Println(strings.Repeat("\n", 30))
	}
}
