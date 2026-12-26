// Package components provides reusable TUI widgets: a keyboard-layout/size
// list picker, a dialog, and key binding definitions.
package components

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type ListModel struct {
	Items        []string
	Selected     int
	Title        string
	AccentColor  color.Color
	VisibleCount int
	HideEnter    bool
	ContentWidth int
	FooterLeft   bool
	Filterable   bool
	Filtering    bool
	Query        string
}

type ListAction int

const (
	ListNone ListAction = iota
	ListConfirm
	ListCancel
)

func (l ListModel) Update(msg tea.KeyPressMsg) (ListModel, ListAction) {
	if l.Filterable && l.Filtering {
		return l.updateFiltering(msg)
	}

	switch msg.String() {
	case "/":
		if l.Filterable {
			l.Filtering = true
			return l, ListNone
		}
	case "up", "k", "left":
		l.move(-1)
	case "down", "j", "right":
		l.move(1)
	case "enter":
		if l.Filterable && len(l.displayItems()) == 0 {
			return l, ListNone
		}
		return l, ListConfirm
	case "q":
		return l, ListCancel
	case "esc":
		if l.Filterable && l.Query != "" {
			l.ResetFilter()
			return l, ListNone
		}
		return l, ListCancel
	}
	return l, ListNone
}

func (l ListModel) updateFiltering(msg tea.KeyPressMsg) (ListModel, ListAction) {
	switch msg.String() {
	case "up":
		l.move(-1)
		return l, ListNone
	case "down":
		l.move(1)
		return l, ListNone
	case "enter":
		if len(l.displayItems()) == 0 {
			return l, ListNone
		}
		return l, ListConfirm
	case "ctrl+u":
		l.Query = ""
		l.Selected = 0
		return l, ListNone
	case "backspace", "ctrl+h":
		l.Query = trimLastRune(l.Query)
		l.Selected = 0
		return l, ListNone
	case "esc":
		l.ResetFilter()
		return l, ListNone
	}
	if text := searchInputText(msg); text != "" {
		l.Query += text
		l.Selected = 0
	}
	return l, ListNone
}

func (l *ListModel) move(delta int) {
	count := len(l.displayItems())
	if count == 0 {
		l.Selected = 0
		return
	}
	l.Selected = max(0, min(l.Selected+delta, count-1))
}

func (l ListModel) SelectedItem() string {
	items := l.displayItems()
	if l.Selected < 0 || l.Selected >= len(items) {
		return ""
	}
	return items[l.Selected]
}

func (l *ListModel) ResetFilter() {
	selected := l.SelectedItem()
	l.Query = ""
	l.Filtering = false
	l.Selected = 0
	if selected == "" {
		return
	}
	for i, item := range l.Items {
		if item == selected {
			l.Selected = i
			return
		}
	}
}

func (l ListModel) View(statusBarStyle lipgloss.Style) string {
	var b strings.Builder

	accent := lipgloss.NewStyle().Foreground(l.AccentColor)
	titleLine := accent.Render(l.Title)
	b.WriteString(titleLine)

	maxWidth := lipgloss.Width(titleLine)
	if l.Filterable {
		b.WriteString("\n\n")
		searchLine := statusBarStyle.Render("/ search")
		if l.Filtering || l.Query != "" {
			searchLine = accent.Render("/") + " " + l.Query
			if l.Filtering {
				searchLine += accent.Render("▏")
			}
		}
		b.WriteString(searchLine)
		maxWidth = max(maxWidth, lipgloss.Width(searchLine))
	}
	b.WriteString("\n\n")

	items := l.displayItems()
	start := l.windowStart(items)

	var itemLines []string
	if l.VisibleCount > 0 {
		for i := start; i < len(items) && len(itemLines) < l.VisibleCount; i++ {
			lines := l.renderItemLines(items[i], i == l.Selected, accent)
			if len(itemLines)+len(lines) > l.VisibleCount {
				if len(itemLines) == 0 && i == l.Selected {
					lines = lines[:l.VisibleCount]
				} else {
					break
				}
			}
			itemLines = append(itemLines, lines...)
		}
	}

	for _, line := range itemLines {
		maxWidth = max(maxWidth, lipgloss.Width(line))
		b.WriteString(line)
		b.WriteString("\n")
	}
	if len(itemLines) < l.VisibleCount {
		for range l.VisibleCount - len(itemLines) {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	helpText := "↵ / enter • q / quit"
	if l.HideEnter {
		helpText = "q / quit"
	}
	if l.Filtering {
		helpText = "esc cancel • ↵ select"
	}
	help := statusBarStyle.Render(helpText)
	if !l.FooterLeft {
		footerWidth := maxWidth
		if l.ContentWidth > 0 {
			footerWidth = l.ContentWidth
		}
		if padding := footerWidth - lipgloss.Width(help); padding > 0 {
			b.WriteString(strings.Repeat(" ", padding))
		}
	}
	b.WriteString(help)

	return b.String()
}

func (l ListModel) displayItems() []string {
	if !l.Filterable || strings.TrimSpace(l.Query) == "" {
		return l.Items
	}
	var items []string
	for _, item := range l.Items {
		if matchesSearch(item, l.Query) {
			items = append(items, item)
		}
	}
	return items
}

func matchesSearch(item, query string) bool {
	item = strings.ToLower(item)
	for _, term := range strings.Fields(strings.ToLower(query)) {
		if !isSubsequence(term, item) {
			return false
		}
	}
	return true
}

func isSubsequence(needle, haystack string) bool {
	need := []rune(needle)
	if len(need) == 0 {
		return true
	}
	i := 0
	for _, r := range haystack {
		if r == need[i] {
			i++
			if i == len(need) {
				return true
			}
		}
	}
	return false
}

func trimLastRune(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	return string(runes[:len(runes)-1])
}

func searchInputText(msg tea.KeyPressMsg) string {
	if msg.Text != "" {
		return msg.Text
	}
	if msg.Mod == 0 && msg.Code >= 32 && msg.Code < 127 {
		return string(msg.Code)
	}
	return ""
}

func (l ListModel) windowStart(items []string) int {
	if len(items) == 0 || l.VisibleCount <= 0 {
		return 0
	}

	rows := make([]int, len(items))
	totalRows := 0
	for i, item := range items {
		rows[i] = len(l.itemTextLines(item))
		totalRows += rows[i]
	}
	if totalRows <= l.VisibleCount {
		return 0
	}

	rowsBetween := func(start, end int) int {
		total := 0
		for i := start; i <= end && i < len(rows); i++ {
			total += rows[i]
		}
		return total
	}

	selected := min(max(l.Selected, 0), len(items)-1)
	start := max(0, selected-1)
	for start < selected && rowsBetween(start, selected) > l.VisibleCount {
		start++
	}
	for start > 0 && rowsBetween(start-1, len(items)-1) <= l.VisibleCount {
		start--
	}
	return start
}

func (l ListModel) itemTextWidth() int {
	if l.ContentWidth <= 2 {
		return 0
	}
	return l.ContentWidth - 2
}

func (l ListModel) itemTextLines(item string) []string {
	width := l.itemTextWidth()
	if width <= 0 || lipgloss.Width(item) <= width {
		return []string{item}
	}
	return strings.Split(ansi.Wrap(item, width, ""), "\n")
}

func (l ListModel) renderItemLines(item string, selected bool, accent lipgloss.Style) []string {
	parts := l.itemTextLines(item)
	lines := make([]string, 0, len(parts))
	for i, part := range parts {
		prefix := "  "
		if i == 0 && selected {
			prefix = "> "
		}
		line := prefix + part
		if selected {
			line = accent.Render(line)
		}
		lines = append(lines, line)
	}
	return lines
}
