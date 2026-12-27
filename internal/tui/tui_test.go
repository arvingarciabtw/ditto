package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/input"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
	basepkg "github.com/arvingarciabtw/ditto/internal/keyboard/base"
)

func testModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return InitModel(config.Default())
}

func TestModel_init(t *testing.T) {
	m := testModel(t)
	cmd := m.Init()
	if cmd != nil {
		t.Errorf("expected nil cmd from Init, got %v", cmd)
	}
}

func TestModel_initHasLayout(t *testing.T) {
	m := testModel(t)
	if m.activeLayout != "qwerty" {
		t.Errorf("expected default layout qwerty, got %q", m.activeLayout)
	}
	if m.activeSize != 75 {
		t.Errorf("expected default size 75, got %d", m.activeSize)
	}
}

/*
TestModel_initHasVisual verifies the persisted visual option becomes model
state directly so every rendering mode uses the same selection.
*/
func TestModel_initHasVisual(t *testing.T) {
	cfg := config.Default()
	cfg.ActiveVisual = config.VisualBoxDraw
	m := InitModel(cfg)
	if m.activeVisual != config.VisualBoxDraw {
		t.Errorf("activeVisual = %q, want %q", m.activeVisual, config.VisualBoxDraw)
	}
}

func updateModel(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	result, _ := m.Update(msg)
	model, ok := result.(Model)
	if !ok {
		t.Fatalf("unexpected type %T from Update", result)
	}
	return model
}

func TestModel_windowSize(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.WindowSizeMsg{Width: 100, Height: 50})
	if m.terminalWidth != 100 {
		t.Errorf("expected width 100, got %d", m.terminalWidth)
	}
	if m.terminalHeight != 50 {
		t.Errorf("expected height 50, got %d", m.terminalHeight)
	}
}

func TestModel_keyPressDown(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
	if !m.pressedKeys[basepkg.KEY_A] {
		t.Error("expected key 30 to be pressed")
	}
}

func TestModel_keyPressUp(t *testing.T) {
	m := testModel(t)
	m.pressedKeys[basepkg.KEY_A] = true
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStateReleased})
	if m.pressedKeys[basepkg.KEY_A] {
		t.Error("expected key 30 to be released")
	}
}

// TestModel_keyRepeatHeld verifies autorepeat keeps a physical key pressed.
func TestModel_keyRepeatHeld(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStateRepeated})
	if !m.pressedKeys[basepkg.KEY_A] {
		t.Error("expected repeated key to remain pressed")
	}
}

// TestModel_unknownKeyState verifies malformed input events do not alter state.
func TestModel_unknownKeyState(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m.pressedKeys[basepkg.KEY_A] = true
	m.capsLock = true

	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStateUnknown})
	if !m.pressedKeys[basepkg.KEY_A] {
		t.Error("expected unknown event to preserve held state")
	}
	if !m.capsLock {
		t.Error("expected unknown event to preserve Caps Lock state")
	}
	if len(m.keycastKeys) != 0 {
		t.Errorf("expected unknown event not to enter keycast history, got %v", m.keycastKeys)
	}
}

// TestModel_capsLockIgnoresRepeat verifies only a real press toggles lock state.
func TestModel_capsLockIgnoresRepeat(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_CAPSLOCK, State: input.KeyStatePressed})
	if !m.capsLock {
		t.Fatal("expected Caps Lock press to enable lock state")
	}

	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_CAPSLOCK, State: input.KeyStateRepeated})
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_CAPSLOCK, State: input.KeyStateReleased})
	if !m.capsLock {
		t.Fatal("expected Caps Lock repeat and release to preserve lock state")
	}

	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_CAPSLOCK, State: input.KeyStatePressed})
	if m.capsLock {
		t.Error("expected second Caps Lock press to disable lock state")
	}
}

func TestModel_toggleLayoutList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	if !m.showLayoutList {
		t.Error("expected showLayoutList to be true after l")
	}
}

func TestModel_toggleSizeList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 's'})
	if !m.showSizeList {
		t.Error("expected showSizeList to be true after ctrl+shift+s")
	}
}

func TestModel_toggleStandardList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'd'})
	if !m.showStandardList {
		t.Error("expected showStandardList to be true after d")
	}
}

func TestModel_toggleThemeList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	if !m.showThemeList {
		t.Error("expected showThemeList to be true after t")
	}
}

func TestModel_themeListClosesLayoutList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	if !m.showThemeList {
		t.Error("expected showThemeList to be true")
	}
	if m.showLayoutList {
		t.Error("expected showLayoutList to be false when theme opens")
	}
}

func TestModel_layoutListClosesThemeList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	if !m.showLayoutList {
		t.Error("expected showLayoutList to be true")
	}
	if m.showThemeList {
		t.Error("expected showThemeList to be false when layout opens")
	}
}

func TestModel_locked_blocksT(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	if m.showThemeList {
		t.Error("expected showThemeList to be false when locked")
	}
}

func TestModel_selectTheme(t *testing.T) {
	m := testModel(t)
	t.Cleanup(func() {
		applyTheme(config.DefaultTheme)
	})

	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	for i, item := range m.themeList.Items {
		if item == "catppuccin mocha" {
			m.themeList.Selected = i
			break
		}
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})

	if m.activeTheme != "catppuccin mocha" {
		t.Errorf("activeTheme = %q, want catppuccin mocha", m.activeTheme)
	}
	if m.showThemeList {
		t.Error("expected showThemeList to be false after confirm")
	}
	if ThemeColor != lipgloss.Color("#f9e2af") {
		t.Errorf("ThemeColor = %v, want #f9e2af from Catppuccin Mocha", ThemeColor)
	}
	if m.layoutList.AccentColor != LayoutColor {
		t.Error("expected picker accents to refresh after selecting a theme")
	}

	persisted, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if persisted.ActiveTheme != "catppuccin mocha" {
		t.Errorf("persisted ActiveTheme = %q, want catppuccin mocha", persisted.ActiveTheme)
	}
}

func TestModel_searchThemeList(t *testing.T) {
	m := testModel(t)
	t.Cleanup(func() {
		applyTheme(config.DefaultTheme)
	})

	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})
	m = updateModel(t, m, tea.KeyPressMsg{Text: "/", Code: '/'})
	if !m.themeList.Filtering {
		t.Fatal("expected theme list to enter filtering after /")
	}
	for _, r := range "tokyo" {
		m = updateModel(t, m, tea.KeyPressMsg{Text: string(r), Code: r})
	}
	if m.themeList.SelectedItem() != "tokyonight" {
		t.Fatalf("selected filtered item = %q, want tokyonight", m.themeList.SelectedItem())
	}

	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.themeList.Filtering || m.themeList.Query != "" {
		t.Error("expected first esc to clear search")
	}
	if !m.showThemeList {
		t.Error("expected theme list to remain open after clearing search")
	}

	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.showThemeList {
		t.Error("expected second esc to close theme list")
	}
}

func TestLoadThemes_bundledCatalog(t *testing.T) {
	t.Setenv("PATH", "")
	themes := LoadThemes()
	if len(themes) < 30 {
		t.Fatalf("bundled catalog has only %d themes", len(themes))
	}
	if themes[0] != config.DefaultTheme {
		t.Errorf("first theme = %q, want %q", themes[0], config.DefaultTheme)
	}
	present := make(map[string]bool, len(themes))
	for _, name := range themes {
		present[name] = true
		if name != strings.ToLower(name) {
			t.Errorf("theme name %q should be lowercase", name)
		}
	}
	for _, want := range []string{"catppuccin mocha", "tokyonight", "gruvbox dark", "dracula", "nord", "rose pine moon"} {
		if !present[want] {
			t.Errorf("bundled catalog missing %q", want)
		}
	}
	for _, name := range themes[1:] {
		if _, ok := loadThemePalette(name); !ok {
			t.Errorf("theme %q has no usable palette", name)
		}
	}
}

func TestParseThemePalette(t *testing.T) {
	content := `# comment
palette = 0=#101010
palette = 1=#ff0000
palette = 2=#00ff00
palette = 3=#ffff00
palette = 4=#0000ff
palette = 5=#ff00ff
palette = 6=#00ffff
palette = 8=#555555
palette = 13=#aa00aa
background = #101010
foreground = #eeeeee
`
	p := parseThemePalette([]byte(content))
	if p.layout != lipgloss.Color("#0000ff") {
		t.Errorf("layout color = %v, want #0000ff", p.layout)
	}
	if p.theme != lipgloss.Color("#ffff00") {
		t.Errorf("theme color = %v, want yellow", p.theme)
	}
	if p.background != lipgloss.Color("#101010") {
		t.Errorf("background color = %v, want #101010", p.background)
	}
	if p.ascii != lipgloss.Color("#eeeeee") {
		t.Errorf("ascii color = %v, want foreground", p.ascii)
	}
	if p.fingers[keyboard.Pinky] != lipgloss.Color("#aa00aa") {
		t.Errorf("pinky finger color = %v, want bright magenta", p.fingers[keyboard.Pinky])
	}
}

func TestModel_themeListAccentAndItems(t *testing.T) {
	m := testModel(t)
	if m.themeList.AccentColor != ThemeColor {
		t.Error("expected theme list accent to match ThemeColor")
	}
	if m.themeList.VisibleCount != 3 {
		t.Errorf("theme list VisibleCount = %d, want 3 to match layout and size lists", m.themeList.VisibleCount)
	}
	if m.themeList.Selected != 0 {
		t.Errorf("theme list Selected = %d, want default index 0", m.themeList.Selected)
	}
	if !m.themeList.Filterable {
		t.Error("expected theme list to support search")
	}
}

func TestModel_themeListAlignmentAndExtraRows(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.WindowSizeMsg{Width: 100, Height: 24})
	m = updateModel(t, m, tea.KeyPressMsg{Code: 't'})

	themeView := ansi.Strip(m.View().Content)
	if !strings.Contains(themeView, "│   Themes") {
		t.Error("expected theme list text to align with other overlays")
	}
	if !strings.Contains(themeView, "│   ↵ / enter • q / quit") {
		t.Error("expected theme list help footer to stay left aligned")
	}
	if want := "," + strings.Repeat("─", 30) + ","; !strings.Contains(themeView, want) {
		t.Error("expected theme list overlay to add one column of right padding")
	}
	if !strings.Contains(themeView, "ayu mirage") {
		t.Error("expected theme list to show five options at the adjusted height")
	}
	if strings.Contains(themeView, "catppuccin frappe") {
		t.Error("expected theme list to render only five options at a time")
	}

	m.showThemeList = false
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	layoutView := ansi.Strip(m.View().Content)
	if !strings.Contains(layoutView, "│   Layouts") {
		t.Error("expected other lists to keep their original padding")
	}
	if want := "," + strings.Repeat("─", 28) + ","; !strings.Contains(layoutView, want) {
		t.Error("expected other lists to keep their original width")
	}
}

func TestModel_helpListUsesSquareWidth(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.WindowSizeMsg{Width: 100, Height: 24})
	m = updateModel(t, m, tea.KeyPressMsg{Code: '?'})

	helpView := ansi.Strip(m.View().Content)
	if !strings.Contains(helpView, "│   Key Bindings") {
		t.Error("expected key bindings list text to stay left aligned")
	}
	if want := "," + strings.Repeat("─", 38) + ","; !strings.Contains(helpView, want) {
		t.Error("expected key bindings overlay to add right padding for its height")
	}
	if !strings.Contains(helpView, "?  key bindings") {
		t.Error("expected key bindings list to include the key bindings item")
	}
}

func TestModel_standardListClosesOthers(t *testing.T) {
	m := testModel(t)
	m.showLayoutList = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'd'})
	if !m.showStandardList {
		t.Error("expected showStandardList to be true")
	}
	if m.showLayoutList {
		t.Error("expected showLayoutList to be false when standard opens")
	}
}

func TestModel_layoutListClosesSizeList(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 's'})
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	if !m.showLayoutList {
		t.Error("expected showLayoutList to be true")
	}
	if m.showSizeList {
		t.Error("expected showSizeList to be closed when layout opens")
	}
}

func TestModel_openQuitDialog(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Text: "q", Code: 'q'})
	if !m.showQuitDialog {
		t.Error("expected showQuitDialog to be true after pressing q")
	}
}

func TestModel_quitCtrlC(t *testing.T) {
	m := testModel(t)
	_, cmd := m.Update(tea.KeyPressMsg{Mod: tea.ModCtrl, Code: 'c'})
	if cmd == nil {
		t.Error("expected tea.Quit cmd from ctrl+c")
	}
}

func TestModel_toggleInfo(t *testing.T) {
	m := testModel(t)
	if !m.showAllInfo {
		t.Error("expected showAllInfo to start true")
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'h'})
	if m.showAllInfo {
		t.Error("expected showAllInfo to be false after toggle")
	}
}

/*
TestModel_toggleVisual verifies the visual shortcut alternates named options
and persists the active selection after each change.
*/
func TestModel_toggleVisual(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'v'})
	if m.activeVisual != config.VisualBoxDraw {
		t.Errorf("activeVisual = %q, want %q", m.activeVisual, config.VisualBoxDraw)
	}
	persisted, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if persisted.ActiveVisual != config.VisualBoxDraw {
		t.Errorf("persisted ActiveVisual = %q, want %q", persisted.ActiveVisual, config.VisualBoxDraw)
	}

	m = updateModel(t, m, tea.KeyPressMsg{Code: 'v'})
	if m.activeVisual != config.VisualASCII {
		t.Errorf("activeVisual = %q, want %q", m.activeVisual, config.VisualASCII)
	}
}

func TestModel_standardListConfirm(t *testing.T) {
	m := testModel(t)
	m.showStandardList = true
	m.standardList.Selected = 1
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.activeStandard != "iso" {
		t.Errorf("expected activeStandard iso, got %q", m.activeStandard)
	}
	if m.showStandardList {
		t.Error("expected standardList to close after confirm")
	}
}

func TestModel_escClosesOverlay(t *testing.T) {
	m := testModel(t)
	m.showLayoutList = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.showLayoutList {
		t.Error("expected layoutList overlay to close on esc")
	}
}

func TestModel_locked_blocksL(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'l'})
	if m.showLayoutList {
		t.Error("expected showLayoutList to be false when locked")
	}
}

func TestModel_locked_blocksS(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 's'})
	if m.showSizeList {
		t.Error("expected showSizeList to be false when locked")
	}
}

func TestModel_locked_blocksC(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m.activeStandard = "jis"
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'c'})
	if m.kanaActive {
		t.Error("expected kanaActive to be false when locked")
	}
}

func TestModel_locked_blocksH(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'h'})
	if !m.showAllInfo {
		t.Error("expected showAllInfo to stay true when locked")
	}
}

func TestModel_toggleKeycastMode(t *testing.T) {
	m := testModel(t)
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'm'})
	if !m.showModeList {
		t.Error("expected showModeList to be true after m")
	}
	if m.keycastMode {
		t.Error("expected keycastMode to still be false")
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.keycastMode {
		t.Error("expected keycastMode to be true after selecting Keycast")
	}
	if m.showModeList {
		t.Error("expected showModeList to be false after confirm")
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'm'})
	if !m.showModeList {
		t.Error("expected showModeList to be true after second m")
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyUp})
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.keycastMode {
		t.Error("expected keycastMode to be false after selecting Default")
	}
	if m.showModeList {
		t.Error("expected showModeList to be false after confirm")
	}
}

func TestModel_keycastKeyDown(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
	if len(m.keycastKeys) != 1 || m.keycastKeys[0].label != "a" {
		t.Errorf("expected keycastKeys [a], got %v", m.keycastKeys)
	}
}

func TestModel_keycastKeyDownUp(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStateReleased})
	if len(m.keycastKeys) != 1 {
		t.Errorf("expected keycastKeys to have 1 key after key-up, got %v", m.keycastKeys)
	}
}

func TestModel_keycastFade(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
	m.keycastKeys[0].pressedAt = time.Now().Add(-2 * time.Second)
	m = updateModel(t, m, keycastFadeMsg{version: 99})
	if len(m.keycastKeys) != 0 {
		t.Errorf("expected keycastKeys empty after fade, got %v", m.keycastKeys)
	}
}

// TestModel_keycastRepeat documents that autorepeat remains visible in history.
func TestModel_keycastRepeat(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStatePressed})
	v1 := m.keycastKeys[0].version
	m.keycastKeys[0].pressedAt = time.Now().Add(-2 * time.Second)
	m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_A, State: input.KeyStateRepeated})
	v2 := m.keycastKeys[1].version
	if len(m.keycastKeys) != 2 {
		t.Fatalf("expected 2 entries after press and repeat, got %v", m.keycastKeys)
	}
	if v1 == v2 {
		t.Error("expected different versions for each press")
	}
	m = updateModel(t, m, keycastFadeMsg{version: 99})
	if len(m.keycastKeys) != 1 || m.keycastKeys[0].version != v2 {
		t.Errorf("expected 1 entry with version %d after first fade, got %v", v2, m.keycastKeys)
	}
	m.keycastKeys[0].pressedAt = time.Now().Add(-2 * time.Second)
	m = updateModel(t, m, keycastFadeMsg{version: 99})
	if len(m.keycastKeys) != 0 {
		t.Errorf("expected empty after second fade, got %v", m.keycastKeys)
	}
}

func TestModel_keycastMaxFive(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	for i := 0; i < 6; i++ {
		m = updateModel(t, m, input.KeyEvent{Code: basepkg.KEY_1 + uint16(i), State: input.KeyStatePressed})
	}
	if len(m.keycastKeys) != 5 {
		t.Errorf("expected 5 keys, got %d: %v", len(m.keycastKeys), m.keycastKeys)
	}
}

func TestModel_keycastToggleNotBlockedByLocked(t *testing.T) {
	m := testModel(t)
	m.locked = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'm'})
	if !m.showModeList {
		t.Error("expected showModeList to be true even when locked")
	}
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m = updateModel(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.keycastMode {
		t.Error("expected keycastMode to be true even when locked")
	}
}

func TestModel_keycastQuitDialog(t *testing.T) {
	m := testModel(t)
	m.keycastMode = true
	m = updateModel(t, m, tea.KeyPressMsg{Text: "q", Code: 'q'})
	if !m.showQuitDialog {
		t.Error("expected quit dialog to open in keycast mode after q")
	}
}

func TestModel_keycastToggleClosesOverlays(t *testing.T) {
	m := testModel(t)
	m.showQuitDialog = true
	m = updateModel(t, m, tea.KeyPressMsg{Code: 'm'})
	if m.showQuitDialog {
		t.Error("expected quit dialog to close when opening mode list")
	}
	if !m.showModeList {
		t.Error("expected showModeList to be true when pressing m")
	}
}
