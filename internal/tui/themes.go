package tui

import (
	"embed"
	"image/color"
	"io/fs"
	"strconv"
	"strings"

	lipgloss "charm.land/lipgloss/v2"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
)

//go:embed themes
var embeddedThemes embed.FS // Ghostty theme definitions (MIT)

type themeCatalog struct {
	names []string
	files map[string]string
}

var bundledThemes = loadThemeCatalog()

func loadThemeCatalog() themeCatalog {
	entries, err := fs.ReadDir(embeddedThemes, "themes")
	if err != nil {
		panic(err)
	}

	catalog := themeCatalog{
		names: []string{config.DefaultTheme},
		files: make(map[string]string, len(entries)),
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.Contains(entry.Name(), ".") {
			continue
		}
		name := strings.ToLower(entry.Name())
		catalog.names = append(catalog.names, name)
		catalog.files[name] = "themes/" + entry.Name()
	}
	return catalog
}

func LoadThemes() []string {
	return append([]string(nil), bundledThemes.names...)
}

func loadThemePalette(name string) (themePalette, bool) {
	path, ok := bundledThemes.files[name]
	if !ok {
		return themePalette{}, false
	}
	data, err := embeddedThemes.ReadFile(path)
	if err != nil {
		return themePalette{}, false
	}
	return parseThemePalette(data), true
}

func parseThemeColor(value string) color.Color {
	c := lipgloss.Color(value)
	if _, ok := c.(lipgloss.NoColor); ok {
		return nil
	}
	return c
}

func parseThemePalette(data []byte) themePalette {
	var palette [16]color.Color
	var background color.Color
	var foreground color.Color
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch key {
		case "palette":
			indexText, colorText, ok := strings.Cut(value, "=")
			if !ok {
				continue
			}
			index, err := strconv.Atoi(strings.TrimSpace(indexText))
			if err != nil || index < 0 || index >= len(palette) {
				continue
			}
			palette[index] = parseThemeColor(strings.TrimSpace(colorText))
		case "background":
			background = parseThemeColor(value)
		case "foreground":
			foreground = parseThemeColor(value)
		}
	}

	base := paletteForDark(isDarkBackgroundColor(background))
	pick := func(index int, fallback color.Color) color.Color {
		if index >= 0 && index < len(palette) && palette[index] != nil {
			return palette[index]
		}
		return fallback
	}
	finger := func(bright, normal int, f keyboard.Finger) color.Color {
		return pick(bright, pick(normal, base.fingers[f]))
	}

	text := foreground
	if text == nil {
		text = base.ascii
	}
	if text == nil && background != nil {
		text = lipgloss.Black
	}

	return themePalette{
		background: background,
		foreground: text,
		layout:     pick(4, base.layout),
		size:       pick(5, base.size),
		standard:   pick(3, base.standard),
		theme:      pick(3, base.theme),
		quit:       pick(1, base.quit),
		quitBorder: pick(8, base.quitBorder),
		mode:       pick(6, base.mode),
		help:       pick(2, base.help),
		fingers: map[keyboard.Finger]color.Color{
			keyboard.Pinky:  finger(13, 5, keyboard.Pinky),
			keyboard.Ring:   finger(12, 4, keyboard.Ring),
			keyboard.Middle: finger(10, 2, keyboard.Middle),
			keyboard.Index:  finger(11, 3, keyboard.Index),
			keyboard.Thumb:  finger(14, 6, keyboard.Thumb),
			keyboard.Any:    finger(9, 1, keyboard.Any),
		},
		fingerFaint:    base.fingerFaint,
		statusBar:      pick(8, base.statusBar),
		statusBarFaint: base.statusBarFaint,
		warningAccent:  pick(2, base.warningAccent),
		ascii:          text,
		asciiFaint:     base.asciiFaint,
		boxDraw:        pick(8, base.boxDraw),
		boxDrawFaint:   base.boxDrawFaint,
	}
}
