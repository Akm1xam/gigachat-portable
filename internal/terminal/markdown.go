package terminal

import (
	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
)

func stringPtr(value string) *string {
	return &value
}

func boolPtr(value bool) *bool {
	return &value
}

func markdownStyle(theme string) ansi.StyleConfig {
	style := styles.DarkStyleConfig

	switch theme {
	case "light":
		style = styles.LightStyleConfig

	case "ascii":
		style = styles.ASCIIStyleConfig
	}

	style.H1.Prefix = ""
	style.H1.Suffix = ""
	style.H2.Prefix = ""
	style.H3.Prefix = ""
	style.H4.Prefix = ""
	style.H5.Prefix = ""
	style.H6.Prefix = ""

	if theme == "ascii" {
		return style
	}

	primary := "#55E8AC"
	secondary := "#79B8FF"
	muted := "#B1BAC4"

	if theme == "light" {
		primary = "#087F5B"
		secondary = "#175CD3"
		muted = "#475569"
	}

	style.Heading.Bold = boolPtr(true)

	style.H1.Prefix = "━ "
	style.H1.Color = stringPtr(primary)
	style.H1.BackgroundColor = nil
	style.H1.Bold = boolPtr(true)

	style.H2.Prefix = "▌ "
	style.H2.Color = stringPtr(primary)
	style.H2.Bold = boolPtr(true)

	style.H3.Prefix = "│ "
	style.H3.Color = stringPtr(secondary)
	style.H3.Bold = boolPtr(true)

	style.H4.Color = stringPtr(muted)
	style.H5.Color = stringPtr(muted)
	style.H6.Color = stringPtr(muted)

	style.H4.Bold = boolPtr(true)
	style.H5.Bold = boolPtr(true)
	style.H6.Bold = boolPtr(true)

	style.Strong.Bold = boolPtr(true)

	style.Link.Color = stringPtr(secondary)

	style.HorizontalRule.Color = stringPtr(muted)

	return style
}
