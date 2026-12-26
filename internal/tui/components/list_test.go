package components

import (
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func testList() ListModel {
	return ListModel{
		Items:        []string{"a", "b", "c"},
		Selected:     0,
		Title:        "Test",
		AccentColor:  color.RGBA{R: 255, G: 0, B: 0, A: 255},
		VisibleCount: 3,
	}
}

func TestListModel_initialSelection(t *testing.T) {
	l := testList()
	if l.Selected != 0 {
		t.Errorf("expected Selected=0, got %d", l.Selected)
	}
}

func TestListModel_navigateDown(t *testing.T) {
	l := testList()
	l, _ = l.Update(tea.KeyPressMsg{Code: 'j'})
	if l.Selected != 1 {
		t.Errorf("expected Selected=1, got %d", l.Selected)
	}
}

func TestListModel_navigateUp(t *testing.T) {
	l := testList()
	l.Selected = 2
	l, _ = l.Update(tea.KeyPressMsg{Code: 'k'})
	if l.Selected != 1 {
		t.Errorf("expected Selected=1, got %d", l.Selected)
	}
}

func TestListModel_staysAtTop(t *testing.T) {
	l := testList()
	l, _ = l.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	_, action := l.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	if action == ListCancel || action == ListConfirm {
		t.Errorf("up at top should not confirm or cancel, got action=%d", action)
	}
}

func TestListModel_staysAtBottom(t *testing.T) {
	l := testList()
	l.Selected = 2
	_, action := l.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if action == ListCancel || action == ListConfirm {
		t.Errorf("down at bottom should not confirm or cancel, got action=%d", action)
	}
}

func TestListModel_confirmEnter(t *testing.T) {
	l := testList()
	_, action := l.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if action != ListConfirm {
		t.Errorf("expected ListConfirm, got %d", action)
	}
}

func TestListModel_cancelQ(t *testing.T) {
	l := testList()
	_, action := l.Update(tea.KeyPressMsg{Code: 'q'})
	if action != ListCancel {
		t.Errorf("expected ListCancel, got %d", action)
	}
}

func TestListModel_cancelEsc(t *testing.T) {
	l := testList()
	_, action := l.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if action != ListCancel {
		t.Errorf("expected ListCancel, got %d", action)
	}
}

func TestListModel_viewContainsTitle(t *testing.T) {
	l := testList()
	v := l.View(lipgloss.NewStyle())
	if !strings.Contains(v, "Test") {
		t.Errorf("view should contain title 'Test', got %q", v)
	}
}

func TestListModel_viewContainsHelp(t *testing.T) {
	l := testList()
	v := l.View(lipgloss.NewStyle())
	if !strings.Contains(v, "enter") {
		t.Errorf("view should contain help text, got %q", v)
	}
}

func TestListModel_emptyItems(t *testing.T) {
	l := ListModel{
		Items:        nil,
		Selected:     0,
		Title:        "Empty",
		AccentColor:  color.RGBA{R: 0, G: 0, B: 255, A: 255},
		VisibleCount: 3,
	}
	_, action := l.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if action == ListConfirm || action == ListCancel {
		t.Error("navigation on empty list should not confirm or cancel")
	}
}

func testFilterList() ListModel {
	return ListModel{
		Items:        []string{"Catppuccin Mocha", "TokyoNight", "Nord", "TokyoNight Day"},
		Selected:     0,
		Title:        "Themes",
		AccentColor:  color.RGBA{R: 255, G: 255, B: 0, A: 255},
		VisibleCount: 3,
		Filterable:   true,
	}
}

func TestListModel_filterSearchAndConfirm(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	if !l.Filtering {
		t.Fatal("expected / to enter filtering")
	}

	for _, r := range "tokyo" {
		l, _ = l.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
	if got := l.SelectedItem(); got != "TokyoNight" {
		t.Fatalf("SelectedItem() = %q, want TokyoNight", got)
	}
	if got := len(l.displayItems()); got != 2 {
		t.Fatalf("displayed items = %d, want 2", got)
	}

	l, _ = l.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if got := l.SelectedItem(); got != "TokyoNight Day" {
		t.Fatalf("SelectedItem() after down = %q, want TokyoNight Day", got)
	}

	l, action := l.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if action != ListConfirm {
		t.Fatalf("enter during filtering action = %d, want ListConfirm", action)
	}
}

func TestListModel_filterFuzzyTerms(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	for _, r := range "cat mocha" {
		l, _ = l.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
	if got := l.SelectedItem(); got != "Catppuccin Mocha" {
		t.Errorf("SelectedItem() = %q, want Catppuccin Mocha", got)
	}
}

func TestListModel_filterQTypesInsteadOfCanceling(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	l, action := l.Update(tea.KeyPressMsg{Text: "q", Code: 'q'})
	if action == ListCancel {
		t.Fatal("typing q during filtering should not cancel")
	}
	if l.Query != "q" {
		t.Errorf("Query = %q, want q", l.Query)
	}
}

func TestListModel_filterEscClearsThenCancels(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	for _, r := range "nor" {
		l, _ = l.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
	l, action := l.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if action != ListNone {
		t.Fatalf("first esc action = %d, want ListNone", action)
	}
	if l.Filtering || l.Query != "" {
		t.Error("first esc should clear filter")
	}
	if got := l.SelectedItem(); got != "Nord" {
		t.Errorf("SelectedItem() after reset = %q, want preserved Nord", got)
	}

	l, action = l.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if action != ListCancel {
		t.Fatalf("second esc action = %d, want ListCancel", action)
	}
}

func TestListModel_filterNoMatchesDoesNotConfirm(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	for _, r := range "zzz" {
		l, _ = l.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
	l, action := l.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if action == ListConfirm {
		t.Error("enter with no matches should not confirm")
	}
}

func TestListModel_filterBackspace(t *testing.T) {
	l := testFilterList()
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	for _, r := range "nord" {
		l, _ = l.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
	l, _ = l.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if l.Query != "nor" {
		t.Errorf("Query after backspace = %q, want nor", l.Query)
	}
}

func TestListModel_wrapsLongItemsWithAlignedContinuation(t *testing.T) {
	l := ListModel{
		Items:        []string{"default", "solarized dark higher contrast", "nord"},
		Selected:     1,
		Title:        "Themes",
		AccentColor:  color.RGBA{R: 255, G: 255, B: 0, A: 255},
		VisibleCount: 4,
		ContentWidth: 22,
		Filterable:   true,
	}
	v := ansi.Strip(l.View(lipgloss.NewStyle()))
	if !strings.Contains(v, "  default\n> solarized dark\n  higher contrast\n  nord") {
		t.Errorf("long item should wrap with aligned continuation, got %q", v)
	}

	l.Selected = 0
	v = ansi.Strip(l.View(lipgloss.NewStyle()))
	if !strings.Contains(v, "> default\n  solarized dark\n  higher contrast") {
		t.Errorf("unselected wrapped item should keep aligned continuation, got %q", v)
	}
}

func TestListModel_filterableViewShowsSearch(t *testing.T) {
	l := testFilterList()
	v := ansi.Strip(l.View(lipgloss.NewStyle()))
	if !strings.Contains(v, "Themes\n\n/ search\n\n") {
		t.Errorf("filterable view should pad search line vertically, got %q", v)
	}
	l, _ = l.Update(tea.KeyPressMsg{Text: "/", Code: '/'})
	l, _ = l.Update(tea.KeyPressMsg{Text: "c", Code: 'c'})
	v = ansi.Strip(l.View(lipgloss.NewStyle()))
	if !strings.Contains(v, "/ c") {
		t.Errorf("filtering view should show query, got %q", v)
	}
}
