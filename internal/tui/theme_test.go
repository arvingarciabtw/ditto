package tui

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/input"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
	basepkg "github.com/arvingarciabtw/ditto/internal/keyboard/base"
)

func themedModel(t *testing.T, theme string) Model {
	t.Helper()
	m := testModel(t)
	m.activeTheme = theme
	applyTheme(theme)
	t.Cleanup(func() {
		applyTheme(config.DefaultTheme)
	})
	return updateModel(t, m, tea.WindowSizeMsg{Width: 100, Height: 36})
}

func TestBundledThemesDeclareBackground(t *testing.T) {
	for _, name := range LoadThemes()[1:] {
		p, ok := loadThemePalette(name)
		if !ok {
			t.Errorf("theme %q has no usable palette", name)
			continue
		}
		if p.background == nil {
			t.Errorf("theme %q background = nil, want declared background", name)
		}
	}
}

func TestDefaultThemeBackgroundTransparent(t *testing.T) {
	m := testModel(t)
	applyTheme(config.DefaultTheme)
	t.Cleanup(func() {
		applyTheme(config.DefaultTheme)
	})
	m = updateModel(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	if ThemeBackground != nil {
		t.Errorf("ThemeBackground = %v, want nil", ThemeBackground)
	}
	view := m.View().Content
	if strings.Contains(view, "\x1b[48;") {
		t.Errorf("default theme view should not paint an explicit background")
	}
}

func TestExplicitThemeBackgroundCoverage(t *testing.T) {
	const (
		theme = "catppuccin mocha"
		bg    = "#1e1e2e"
	)
	t.Run("main", func(t *testing.T) {
		m := themedModel(t, theme)
		if ThemeBackground != lipgloss.Color(bg) {
			t.Fatalf("ThemeBackground = %v, want %s", ThemeBackground, bg)
		}
		content := m.View().Content
		if !strings.Contains(ansi.Strip(content), "qwerty") {
			t.Fatal("expected main view status bar")
		}
		assertCanvasBackground(t, content, bg, 100, 36)

		m.showAllInfo = false
		assertCanvasBackground(t, m.View().Content, bg, 100, 36)
	})

	t.Run("warning", func(t *testing.T) {
		m := themedModel(t, theme)
		m = updateModel(t, m, tea.WindowSizeMsg{Width: 40, Height: 4})
		content := m.View().Content
		if !strings.Contains(ansi.Strip(content), "Terminal size too small") {
			t.Fatal("expected warning view")
		}
		assertCanvasBackground(t, content, bg, 40, 4)
	})

	t.Run("keycast", func(t *testing.T) {
		m := themedModel(t, theme)
		m.keycastMode = true
		m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
		assertCanvasBackground(t, m.View().Content, bg, 100, 36)

		m.showAllInfo = false
		assertCanvasBackground(t, m.View().Content, bg, 100, 36)
	})

	overlays := []struct {
		name string
		open func(*Model)
	}{
		{name: "layouts", open: func(m *Model) { m.showLayoutList = true }},
		{name: "sizes", open: func(m *Model) { m.showSizeList = true }},
		{name: "standards", open: func(m *Model) { m.showStandardList = true }},
		{name: "themes", open: func(m *Model) { m.showThemeList = true }},
		{name: "quit", open: func(m *Model) { m.showQuitDialog = true }},
		{name: "modes", open: func(m *Model) { m.showModeList = true }},
		{name: "help", open: func(m *Model) { m.showHelpList = true }},
	}
	for _, tc := range overlays {
		t.Run("overlay_"+tc.name, func(t *testing.T) {
			m := themedModel(t, theme)
			tc.open(&m)
			assertCanvasBackground(t, m.View().Content, bg, 100, 36)
		})
	}
}

func TestThemeBackgroundLightDarkDecisions(t *testing.T) {
	previous := isDarkBackground
	t.Cleanup(func() {
		isDarkBackground = previous
		applyTheme(config.DefaultTheme)
	})

	isDarkBackground = false
	dark := parseThemePalette([]byte("background = #101010\n"))
	if dark.layout != lipgloss.BrightBlue {
		t.Errorf("dark theme layout = %v, want light-terminal fallback %v", dark.layout, lipgloss.BrightBlue)
	}
	if !dark.fingerFaint || dark.statusBarFaint || dark.asciiFaint || dark.boxDrawFaint {
		t.Errorf("dark theme faint flags = finger:%v status:%v ascii:%v box:%v, want dark defaults", dark.fingerFaint, dark.statusBarFaint, dark.asciiFaint, dark.boxDrawFaint)
	}
	if dark.fingers[keyboard.Pinky] != darkFingerColors[keyboard.Pinky] {
		t.Errorf("dark theme pinky = %v, want dark fallback", dark.fingers[keyboard.Pinky])
	}

	isDarkBackground = true
	light := parseThemePalette([]byte("background = #ffffff\n"))
	if light.layout != lipgloss.Blue {
		t.Errorf("light theme layout = %v, want dark-terminal fallback %v", light.layout, lipgloss.Blue)
	}
	if light.fingerFaint || !light.statusBarFaint || !light.asciiFaint || !light.boxDrawFaint {
		t.Errorf("light theme faint flags = finger:%v status:%v ascii:%v box:%v, want light defaults", light.fingerFaint, light.statusBarFaint, light.asciiFaint, light.boxDrawFaint)
	}
	if light.fingers[keyboard.Pinky] != lightFingerColors[keyboard.Pinky] {
		t.Errorf("light theme pinky = %v, want light fallback", light.fingers[keyboard.Pinky])
	}

	isDarkBackground = true
	missing := parseThemePalette([]byte("foreground = #ffffff\n"))
	if missing.background != nil {
		t.Errorf("missing theme background = %v, want nil", missing.background)
	}
	if missing.layout != lipgloss.BrightBlue || !missing.fingerFaint {
		t.Errorf("missing background theme should fall back to terminal dark palette")
	}

	isDarkBackground = false
	missing = parseThemePalette([]byte("foreground = #000000\n"))
	if missing.background != nil {
		t.Errorf("missing theme background = %v, want nil", missing.background)
	}
	if missing.layout != lipgloss.Blue || !missing.statusBarFaint {
		t.Errorf("missing background theme should fall back to terminal light palette")
	}

	invalid := parseThemePalette([]byte("background = invalid\n"))
	if invalid.background != nil {
		t.Errorf("invalid theme background = %v, want nil", invalid.background)
	}
}

func TestDefaultThemeUsesTerminalDarkness(t *testing.T) {
	previous := isDarkBackground
	t.Cleanup(func() {
		isDarkBackground = previous
		applyTheme(config.DefaultTheme)
	})

	isDarkBackground = true
	dark := defaultPalette()
	if dark.background != nil || dark.layout != lipgloss.BrightBlue || !dark.fingerFaint {
		t.Errorf("dark default palette = background:%v layout:%v fingerFaint:%v", dark.background, dark.layout, dark.fingerFaint)
	}

	isDarkBackground = false
	light := defaultPalette()
	if light.background != nil || light.layout != lipgloss.Blue || !light.statusBarFaint {
		t.Errorf("light default palette = background:%v layout:%v statusBarFaint:%v", light.background, light.layout, light.statusBarFaint)
	}
}

func TestExplicitLightThemeListTextForeground(t *testing.T) {
	const (
		theme = "catppuccin latte"
		bg    = "#eff1f5"
		fg    = "#4c4f69"
	)
	t.Run("theme list", func(t *testing.T) {
		m := themedModel(t, theme)
		m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
		content := m.View().Content
		assertCanvasBackground(t, content, bg, 100, 36)
		assertTextHasForeground(t, content, "atom one dark", fg)
	})

	t.Run("key bindings", func(t *testing.T) {
		m := themedModel(t, theme)
		m = updateModel(t, m, tea.KeyPressMsg{Code: '?'})
		content := m.View().Content
		assertCanvasBackground(t, content, bg, 100, 36)
		assertTextHasForeground(t, content, "l  layout", fg)
	})

	t.Run("quit dialog", func(t *testing.T) {
		m := themedModel(t, theme)
		m.showQuitDialog = true
		content := m.View().Content
		assertCanvasBackground(t, content, bg, 100, 36)
		assertTextHasForeground(t, content, "Are you sure you want", fg)
	})
}

func assertTextHasForeground(t *testing.T, content, text, foreground string) {
	t.Helper()
	want := ansi.Style{}.ForegroundColor(lipgloss.Color(foreground)).String()
	glyphs := testForegroundGlyphs(content)
	target := []rune(text)
	for start := 0; start+len(target) <= len(glyphs); start++ {
		matched := true
		for i, r := range target {
			if glyphs[start+i].r != r {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		all := true
		for i := range target {
			if glyphs[start+i].fg != want {
				all = false
				break
			}
		}
		if all {
			return
		}
	}
	t.Fatalf("text %q with foreground %q not found in view", text, foreground)
}

type testForegroundGlyph struct {
	r  rune
	fg string
}

func testForegroundGlyphs(content string) []testForegroundGlyph {
	var glyphs []testForegroundGlyph
	active := ""
	for i := 0; i < len(content); {
		if content[i] == 0x1b {
			end := ansiSequenceEnd(content, i)
			seq := content[i:end]
			switch {
			case seq == "\x1b[m" || seq == "\x1b[0m":
				active = ""
			case testSGRSetsForeground(seq):
				active = seq
			}
			i = end
			continue
		}
		r, size := utf8.DecodeRuneInString(content[i:])
		glyphs = append(glyphs, testForegroundGlyph{r: r, fg: active})
		i += size
	}
	return glyphs
}

func testSGRSetsForeground(seq string) bool {
	if !strings.HasPrefix(seq, "\x1b[") || !strings.HasSuffix(seq, "m") {
		return false
	}
	fields := strings.Split(seq[2:len(seq)-1], ";")
	for i := 0; i < len(fields); i++ {
		if fields[i] == "" {
			continue
		}
		code, err := strconv.Atoi(fields[i])
		if err != nil {
			continue
		}
		switch {
		case code == 38:
			return true
		case code >= 30 && code <= 37, code >= 90 && code <= 97:
			return true
		case code == 48:
			if i+1 < len(fields) {
				mode, err := strconv.Atoi(fields[i+1])
				if err == nil {
					switch mode {
					case 2:
						i += 4
					case 5:
						i += 2
					}
				}
			}
		}
	}
	return false
}

func assertCanvasBackground(t *testing.T, content, background string, width, height int) {
	t.Helper()
	want := ansi.Style{}.BackgroundColor(lipgloss.Color(background)).String()
	lines := strings.Split(content, "\n")
	if len(lines) != height {
		t.Fatalf("canvas height = %d, want %d", len(lines), height)
	}
	for y, line := range lines {
		if got := ansi.StringWidth(line); got != width {
			t.Fatalf("line %d width = %d, want %d", y, got, width)
		}
		active := ""
		col := 0
		for i := 0; i < len(line); {
			if line[i] == 0x1b {
				end := ansiSequenceEnd(line, i)
				seq := line[i:end]
				switch {
				case seq == want:
					active = want
				case strings.HasPrefix(seq, "\x1b[48;"):
					active = seq
				case seq == "\x1b[m" || seq == "\x1b[0m":
					active = ""
				}
				i = end
				continue
			}
			r, size := utf8.DecodeRuneInString(line[i:])
			i += size
			w := ansi.StringWidth(string(r))
			if w == 0 {
				continue
			}
			if active != want {
				t.Fatalf("line %d col %d background = %q, want %q", y, col, active, want)
			}
			col += w
		}
	}
}
