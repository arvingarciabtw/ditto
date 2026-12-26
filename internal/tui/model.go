/*
Package tui implements the Bubble Tea model, update, view loop
along with the TUI styling and overlay components.
*/
package tui

import (
	"fmt"
	"image/color"
	"time"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
	"github.com/arvingarciabtw/ditto/internal/tui/components"
)

/*
keycastEntry records a rendered key press and its display metadata so keycast
mode can color, order, and expire entries independently of held-key state.
*/
type keycastEntry struct {
	label     string
	version   int
	finger    keyboard.Finger
	pressedAt time.Time
}

/*
Model contains all persisted choices, transient input state, and overlay state
owned by the Bubble Tea update loop.
*/
type Model struct {
	activeLayout   string
	activeSize     int
	activeStandard string
	activeVisual   string
	activeTheme    string
	locked         bool

	layoutList   components.ListModel
	sizeList     components.ListModel
	standardList components.ListModel
	themeList    components.ListModel
	modeList     components.ListModel
	helpList     components.ListModel
	quitDialog   components.DialogModel

	showLayoutList   bool
	showSizeList     bool
	showStandardList bool
	showThemeList    bool
	showModeList     bool
	showHelpList     bool
	showQuitDialog   bool
	showAllInfo      bool

	pressedKeys    map[uint16]bool
	capsLock       bool
	kanaKeyHeld    bool
	kanaActive     bool
	hangeulKeyHeld bool
	hangeulActive  bool

	terminalWidth  int
	terminalHeight int

	keycastMode         bool
	keycastKeys         []keycastEntry
	keycastFadeVer      int
	keycastFingerColors bool
}

/*
InitModel constructs the initial TUI state from validated configuration and
synchronizes each picker with its active value.
*/
func InitModel(cfg config.Config) Model {
	themes := LoadThemes()
	activeTheme := cfg.ActiveTheme
	if activeTheme == "" {
		activeTheme = config.DefaultTheme
	}
	applyTheme(activeTheme)

	layoutList := newList(keyboard.LayoutListItems, "Layouts", LayoutColor, cfg.ActiveLayout)
	sizeList := newList(keyboard.LayoutSizeItems, "Sizes", SizeColor, fmt.Sprintf("%d%%", cfg.ActiveSize))
	standardList := newList(keyboard.StandardListItems, "Standards", StandardColor, cfg.ActiveStandard)
	themeList := newList(themes, "Themes", ThemeColor, activeTheme)
	themeList.FooterLeft = true
	themeList.Filterable = true

	showAllInfo := true
	if cfg.ShowAllInfo != nil {
		showAllInfo = *cfg.ShowAllInfo
	}

	helpItems := dedupBindings(components.Commands)

	return Model{
		layoutList:   layoutList,
		sizeList:     sizeList,
		standardList: standardList,
		themeList:    themeList,
		modeList: components.ListModel{
			Items:        []string{"Default", "Keycast"},
			Selected:     0,
			Title:        "Mode",
			AccentColor:  ModeColor,
			VisibleCount: 2,
		},
		helpList: components.ListModel{
			Items:        helpItems,
			Selected:     0,
			Title:        "Key Bindings",
			AccentColor:  HelpColor,
			VisibleCount: 0,
			HideEnter:    true,
			FooterLeft:   true,
		},
		quitDialog: components.DialogModel{
			AccentColor: QuitColor,
			Prompt:      "Are you sure you want to quit?",
			LeftLabel:   "Quit",
			RightLabel:  "Cancel",
		},

		activeLayout:   cfg.ActiveLayout,
		activeSize:     cfg.ActiveSize,
		activeStandard: cfg.ActiveStandard,
		activeVisual:   cfg.ActiveVisual,
		activeTheme:    activeTheme,
		locked:         cfg.Locked,

		showLayoutList:   false,
		showSizeList:     false,
		showStandardList: false,
		showThemeList:    false,
		showAllInfo:      showAllInfo,

		pressedKeys: make(map[uint16]bool),
	}
}

/*
saveConfig extracts only persistent user choices from the model so transient
terminal, input, and overlay state never reaches the config file.
*/
func (m Model) saveConfig() config.Config {
	v := m.showAllInfo

	return config.Config{
		ActiveLayout:   m.activeLayout,
		ActiveSize:     m.activeSize,
		ActiveStandard: m.activeStandard,
		ActiveVisual:   m.activeVisual,
		ActiveTheme:    m.activeTheme,
		Locked:         m.locked,
		ShowAllInfo:    &v,
	}
}

func newList(items []string, title string, accent color.Color, selected string) components.ListModel {
	list := components.ListModel{
		Items:        items,
		Title:        title,
		AccentColor:  accent,
		VisibleCount: 3,
	}
	for i, item := range items {
		if item == selected {
			list.Selected = i
			break
		}
	}
	return list
}

func (m *Model) syncThemeColors() {
	m.layoutList.AccentColor = LayoutColor
	m.sizeList.AccentColor = SizeColor
	m.standardList.AccentColor = StandardColor
	m.themeList.AccentColor = ThemeColor
	m.modeList.AccentColor = ModeColor
	m.helpList.AccentColor = HelpColor
	m.quitDialog.AccentColor = QuitColor
}

/*
dedupBindings builds ordered help rows while collapsing bindings that share a
key, such as the standard-specific character overlay command.
*/
func dedupBindings(b components.Bindings) []string {
	/*
		binding pairs a displayed key with its description while preserving the
		deliberate help ordering before duplicate keys are removed.
	*/
	type binding struct {
		key  string
		desc string
	}

	order := []binding{
		{b.Size.Help().Key, b.Size.Help().Desc},
		{b.Layout.Help().Key, b.Layout.Help().Desc},
		{b.Standard.Help().Key, b.Standard.Help().Desc},
		{b.Theme.Help().Key, b.Theme.Help().Desc},
		{b.Visual.Help().Key, b.Visual.Help().Desc},
		{b.Keycast.Help().Key, b.Keycast.Help().Desc},
		{b.Kana.Help().Key, b.Kana.Help().Desc},
		{b.Finger.Help().Key, b.Finger.Help().Desc},
		{b.HideKey.Help().Key, b.HideKey.Help().Desc},
		{b.Quit.Help().Key, b.Quit.Help().Desc},
		{b.KeyBindings.Help().Key, b.KeyBindings.Help().Desc},
	}

	seen := make(map[string]bool)
	var items []string
	for _, b := range order {
		if seen[b.key] {
			continue
		}
		seen[b.key] = true
		items = append(items, b.key+"  "+b.desc)
	}

	return items
}
