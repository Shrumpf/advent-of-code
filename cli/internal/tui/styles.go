package tui

import (
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/lipgloss"
)

// Palette taken from the adventofcode.com stylesheet.
const (
	hexBg     = "#0f0f23" // page background
	hexText   = "#cccccc" // body text
	hexLink   = "#009900" // links / nav
	hexHover  = "#99ff99" // hovered link
	hexTitle  = "#00cc00" // "Advent of Code" header
	hexGold   = "#ffff66" // gold stars
	hexSilver = "#9999cc" // silver stars (one part done)
	hexWhite  = "#ffffff" // <em>, headings
	hexQuiet  = "#666666" // .quiet / calendar day numbers
	hexDim    = "#333340" // borders, locked days
	hexCodeBg = "#10101a" // <code> background
	hexError  = "#ff6666"
)

var (
	cText   = lipgloss.Color(hexText)
	cLink   = lipgloss.Color(hexLink)
	cHover  = lipgloss.Color(hexHover)
	cTitle  = lipgloss.Color(hexTitle)
	cGold   = lipgloss.Color(hexGold)
	cSilver = lipgloss.Color(hexSilver)
	cWhite  = lipgloss.Color(hexWhite)
	cQuiet  = lipgloss.Color(hexQuiet)
	cDim    = lipgloss.Color(hexDim)
	cError  = lipgloss.Color(hexError)

	sText     = lipgloss.NewStyle().Foreground(cText)
	sTitle    = lipgloss.NewStyle().Foreground(cTitle).Bold(true)
	sLink     = lipgloss.NewStyle().Foreground(cLink)
	sHover    = lipgloss.NewStyle().Foreground(cHover).Bold(true)
	sGold     = lipgloss.NewStyle().Foreground(cGold)
	sGoldBold = lipgloss.NewStyle().Foreground(cGold).Bold(true)
	sSilver   = lipgloss.NewStyle().Foreground(cSilver)
	sEm       = lipgloss.NewStyle().Foreground(cWhite).Bold(true)
	sQuiet    = lipgloss.NewStyle().Foreground(cQuiet)
	sDim      = lipgloss.NewStyle().Foreground(cDim)
	sError    = lipgloss.NewStyle().Foreground(cError)
	sSuccess  = lipgloss.NewStyle().Foreground(cTitle)

	sDialog = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(cDim).
		Background(lipgloss.Color(hexCodeBg)).
		Padding(1, 3)
)

// section renders an AoC-style "--- Title ---" heading.
func section(title string) string {
	return sEm.Render("--- " + title + " ---")
}

// navItem renders a bracketed nav link like the site header; the hotkey is
// shown in the hover colour so it's discoverable.
func navItem(label, key string, active bool) string {
	style := sLink
	if active {
		style = sHover
	}
	return style.Render("[") + sHover.Render(key) + style.Render(" "+label+"]")
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
func uintPtr(u uint) *uint    { return &u }

// puzzleStyle is a Glamour theme mirroring the puzzle <article> styling.
func puzzleStyle() ansi.StyleConfig {
	return ansi.StyleConfig{
		Document: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{Color: strPtr(hexText)},
			Margin:         uintPtr(0),
		},
		Paragraph: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: strPtr(hexText)}},
		Heading: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{BlockSuffix: "\n", Color: strPtr(hexWhite), Bold: boolPtr(true)},
		},
		H1:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Prefix: "--- ", Suffix: " ---"}},
		H2:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Prefix: "--- ", Suffix: " ---"}},
		H3:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Prefix: "--- ", Suffix: " ---"}},
		Strong: ansi.StylePrimitive{Color: strPtr(hexWhite), Bold: boolPtr(true)},
		Emph:   ansi.StylePrimitive{Color: strPtr(hexWhite), Italic: boolPtr(true)},
		Link:   ansi.StylePrimitive{Color: strPtr(hexLink)},
		LinkText: ansi.StylePrimitive{
			Color: strPtr(hexLink),
		},
		List:        ansi.StyleList{LevelIndent: 2},
		Item:        ansi.StylePrimitive{BlockPrefix: "• "},
		Enumeration: ansi.StylePrimitive{BlockPrefix: ". "},
		BlockQuote: ansi.StyleBlock{
			Indent:      uintPtr(1),
			IndentToken: strPtr("│ "),
		},
		HorizontalRule: ansi.StylePrimitive{Color: strPtr(hexDim), Format: "\n--------\n"},
		Code: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           strPtr(hexText),
				BackgroundColor: strPtr(hexCodeBg),
			},
		},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{
				StylePrimitive: ansi.StylePrimitive{Color: strPtr(hexText)},
				Margin:         uintPtr(2),
			},
		},
		Table: ansi.StyleTable{
			CenterSeparator: strPtr("┼"),
			ColumnSeparator: strPtr("│"),
			RowSeparator:    strPtr("─"),
		},
	}
}
