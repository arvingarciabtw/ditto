package tui

import (
	"image/color"
	"os"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
)

var (
	ThemeBackground color.Color
	ThemeForeground color.Color
	LayoutColor     color.Color
	SizeColor       color.Color
	StandardColor   color.Color
	ThemeColor      color.Color
	QuitColor       color.Color
	QuitBorderColor color.Color
	ModeColor       color.Color
	HelpColor       color.Color
	OverlayBase     lipgloss.Style
	OverlayBoxDraw  lipgloss.Style
	StatusBarStyle  lipgloss.Style
	FingerStyle     map[keyboard.Finger]lipgloss.Style
	FingerActive    map[keyboard.Finger]lipgloss.Style
	WarningStyle    lipgloss.Style
	WarningAccent   lipgloss.Style
	ASCIIStyle      lipgloss.Style
	BoxDrawStyle    lipgloss.Style
)

var isDarkBackground bool

var KeyboardBorder = lipgloss.Border{
	Top:         "─",
	Bottom:      "─",
	Left:        "│",
	Right:       "│",
	TopLeft:     ",",
	TopRight:    ",",
	BottomLeft:  "'",
	BottomRight: "'",
}

var KeyboardBorderBoxDraw = lipgloss.Border{
	Top:         "─",
	Bottom:      "─",
	Left:        "│",
	Right:       "│",
	TopLeft:     "╭",
	TopRight:    "╮",
	BottomLeft:  "╰",
	BottomRight: "╯",
}

func init() {
	isDarkBackground = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)

	OverlayBase = lipgloss.NewStyle().
		Border(KeyboardBorder).
		Padding(1, 3)

	OverlayBoxDraw = lipgloss.NewStyle().
		Border(KeyboardBorderBoxDraw).
		Padding(1, 3)

	applyTheme(config.DefaultTheme)
}

func applyPalette(p themePalette) {
	ThemeBackground = p.background
	ThemeForeground = p.foreground
	LayoutColor = p.layout
	SizeColor = p.size
	StandardColor = p.standard
	ThemeColor = p.theme
	QuitColor = p.quit
	QuitBorderColor = p.quitBorder
	ModeColor = p.mode
	HelpColor = p.help

	FingerStyle = make(map[keyboard.Finger]lipgloss.Style, len(p.fingers))
	FingerActive = make(map[keyboard.Finger]lipgloss.Style, len(p.fingers))
	for fng, c := range p.fingers {
		base := lipgloss.NewStyle().Foreground(c)
		FingerStyle[fng] = colorStyle(c, p.fingerFaint)
		FingerActive[fng] = base.Bold(true).Italic(true)
	}

	StatusBarStyle = colorStyle(p.statusBar, p.statusBarFaint)
	WarningStyle = lipgloss.NewStyle()
	WarningAccent = lipgloss.NewStyle().Foreground(p.warningAccent)
	ASCIIStyle = colorStyle(p.ascii, p.asciiFaint)
	BoxDrawStyle = colorStyle(p.boxDraw, p.boxDrawFaint)
}

func colorStyle(c color.Color, faint bool) lipgloss.Style {
	style := lipgloss.NewStyle()
	if c != nil {
		style = style.Foreground(c)
	}
	if faint {
		style = style.Faint(true)
	}
	return style
}
