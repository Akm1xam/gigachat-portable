package terminal

import "testing"

func TestMarkdownStyle(t *testing.T) {
	dark := markdownStyle("dark")

	if dark.H1.Prefix != "━ " {
		t.Fatalf("неверный префикс H1: %q", dark.H1.Prefix)
	}

	if dark.H2.Prefix != "▌ " {
		t.Fatalf("неверный префикс H2: %q", dark.H2.Prefix)
	}

	if dark.H3.Prefix != "│ " {
		t.Fatalf("неверный префикс H3: %q", dark.H3.Prefix)
	}

	if dark.H2.Prefix == "## " || dark.H3.Prefix == "### " {
		t.Fatal("стандартные Markdown-префиксы не убраны")
	}

	if dark.H2.Color == nil || *dark.H2.Color != "#55E8AC" {
		t.Fatal("неверный цвет H2")
	}

	ascii := markdownStyle("ascii")

	if ascii.H1.Prefix != "" || ascii.H2.Prefix != "" {
		t.Fatal("в ascii-теме остались префиксы заголовков")
	}
}
