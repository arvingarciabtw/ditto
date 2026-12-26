package tui

import (
	"image/color"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
)

type themePalette struct {
	layout     color.Color
	size       color.Color
	standard   color.Color
	theme      color.Color
	quit       color.Color
	quitBorder color.Color
	mode       color.Color
	help       color.Color

	fingers     map[keyboard.Finger]color.Color
	fingerFaint bool

	statusBar      color.Color
	statusBarFaint bool
	warningAccent  color.Color
	ascii          color.Color
	asciiFaint     bool
	boxDraw        color.Color
	boxDrawFaint   bool
}

var darkFingerColors = map[keyboard.Finger]color.Color{
	keyboard.Pinky:  lipgloss.BrightMagenta,
	keyboard.Ring:   lipgloss.BrightBlue,
	keyboard.Middle: lipgloss.BrightGreen,
	keyboard.Index:  lipgloss.BrightYellow,
	keyboard.Thumb:  lipgloss.BrightCyan,
	keyboard.Any:    lipgloss.BrightRed,
}

var lightFingerColors = map[keyboard.Finger]color.Color{
	keyboard.Pinky:  lipgloss.Magenta,
	keyboard.Ring:   lipgloss.Blue,
	keyboard.Middle: lipgloss.Green,
	keyboard.Index:  lipgloss.Yellow,
	keyboard.Thumb:  lipgloss.Cyan,
	keyboard.Any:    lipgloss.Red,
}

func defaultPalette() themePalette {
	if isDarkBackground {
		return themePalette{
			layout:        lipgloss.BrightBlue,
			size:          lipgloss.BrightMagenta,
			standard:      lipgloss.BrightYellow,
			theme:         lipgloss.BrightYellow,
			quit:          lipgloss.BrightRed,
			quitBorder:    lipgloss.BrightBlack,
			mode:          lipgloss.BrightCyan,
			help:          lipgloss.BrightGreen,
			fingers:       darkFingerColors,
			fingerFaint:   true,
			statusBar:     lipgloss.BrightBlack,
			warningAccent: lipgloss.BrightGreen,
			ascii:         lipgloss.White,
			boxDraw:       lipgloss.BrightBlack,
		}
	}
	return themePalette{
		layout:         lipgloss.Blue,
		size:           lipgloss.Magenta,
		standard:       lipgloss.Yellow,
		theme:          lipgloss.Yellow,
		quit:           lipgloss.Red,
		quitBorder:     lipgloss.Black,
		mode:           lipgloss.Cyan,
		help:           lipgloss.Green,
		fingers:        lightFingerColors,
		statusBarFaint: true,
		warningAccent:  lipgloss.Green,
		asciiFaint:     true,
		boxDrawFaint:   true,
	}
}

func applyTheme(name string) {
	applyPalette(resolveThemePalette(name))
}

func resolveThemePalette(name string) themePalette {
	lookup := strings.ToLower(name)
	if lookup == "" || lookup == config.DefaultTheme {
		return defaultPalette()
	}
	if palette, ok := loadThemePalette(lookup); ok {
		return palette
	}
	return defaultPalette()
}
