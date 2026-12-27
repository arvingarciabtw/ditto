package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	ansi "github.com/charmbracelet/x/ansi"

	"github.com/arvingarciabtw/ditto/internal/config"
	"github.com/arvingarciabtw/ditto/internal/keyboard"
	"github.com/arvingarciabtw/ditto/internal/tui/components"
)

/*
View renders the active display mode and any overlay into Bubble Tea's
alternate-screen view, keeping presentation derived from model state.
*/
func (m Model) View() tea.View {
	const (
		defaultOverlayWidth = 30
		overlayContentWidth = defaultOverlayWidth - 8
	)

	var s string
	if m.keycastMode {
		s = keycastView(m)
	} else {
		s = base(m)
	}

	if m.hasOverlay() {
		tw, th := m.terminalWidth, m.terminalHeight
		var ov string
		var h int

		ob := OverlayBase
		if m.activeVisual == config.VisualBoxDraw {
			ob = OverlayBoxDraw
		}

		overlayWidth := defaultOverlayWidth
		overlayHeight := func(minH, maxH int) int {
			return min(th, max(minH, min(th-4, maxH)))
		}
		squareWidth := func(height int) int {
			return max(defaultOverlayWidth+1, 2*height+1)
		}
		render := func(style lipgloss.Style, contents string) string {
			return style.Width(overlayWidth).Height(h).Render(contents)
		}

		switch {
		case m.showLayoutList:
			h = overlayHeight(11, 13)
			m.layoutList.VisibleCount = max(0, h-8)
			ov = render(ob.BorderForeground(LayoutColor), m.layoutList.View(StatusBarStyle))
		case m.showSizeList:
			h = overlayHeight(11, 13)
			m.sizeList.VisibleCount = max(0, h-8)
			ov = render(ob.BorderForeground(SizeColor), m.sizeList.View(StatusBarStyle))
		case m.showStandardList:
			h = overlayHeight(11, 13)
			m.standardList.VisibleCount = max(0, h-8)
			ov = render(ob.BorderForeground(StandardColor), m.standardList.View(StatusBarStyle))
		case m.showThemeList:
			h = overlayHeight(14, 15)
			overlayWidth = squareWidth(h) + 1
			m.themeList.VisibleCount = max(0, h-10)
			m.themeList.ContentWidth = overlayContentWidth
			ov = render(ob.PaddingRight(3+overlayWidth-defaultOverlayWidth).BorderForeground(ThemeColor), m.themeList.View(StatusBarStyle))
		case m.showQuitDialog:
			h = 8
			ov = render(ob.BorderForeground(QuitBorderColor), m.quitDialog.View())
		case m.showModeList:
			h = 8
			m.modeList.VisibleCount = 2
			ov = render(ob.BorderForeground(ModeColor), m.modeList.View(StatusBarStyle))
		case m.showHelpList:
			h = overlayHeight(13, 19)
			overlayWidth = squareWidth(h) + 1
			m.helpList.VisibleCount = max(0, h-8)
			ov = render(ob.PaddingRight(3+overlayWidth-defaultOverlayWidth).BorderForeground(HelpColor), m.helpList.View(StatusBarStyle))
		}

		x := (tw - overlayWidth) / 2
		y := (th - h) / 2

		s = overlay(s, ov, x, y)
	}

	s = paintCanvas(s, m.terminalWidth, m.terminalHeight, ThemeBackground, ThemeForeground)

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func (m Model) hasOverlay() bool {
	return m.showLayoutList || m.showSizeList || m.showStandardList || m.showThemeList || m.showQuitDialog || m.showModeList || m.showHelpList
}

/*
base renders the full keyboard view with its optional information bars,
returning a size warning instead when the configured keyboard cannot fit.
*/
func base(m Model) string {
	tw, th := m.terminalWidth, m.terminalHeight
	if tw == 0 || th == 0 {
		return ""
	}

	style := ASCIIStyle
	if m.activeVisual == config.VisualBoxDraw {
		style = BoxDrawStyle
	}
	boxDraw := m.activeVisual == config.VisualBoxDraw
	kb := keyboard.Render(m.activeLayout, m.activeSize, m.activeStandard, m.pressedKeys, FingerStyle, FingerActive, boxDraw, style)
	kh := strings.Count(kb, "\n") + 1
	kw := 0
	for line := range strings.SplitSeq(kb, "\n") {
		if w := lipgloss.Width(line); w > kw {
			kw = w
		}
	}

	neededH, neededW := kh, kw
	if m.showAllInfo {
		neededH += 4
	}

	if th < neededH || tw < neededW {
		return warning(tw, th, neededW, neededH)
	}

	if !m.showAllInfo {
		return lipgloss.Place(tw, th, lipgloss.Center, lipgloss.Center, kb)
	}

	top := topBar(m, kw)
	bar := statusBar(m, kw)
	content := top + "\n" + kb + "\n" + bar

	return lipgloss.Place(tw, th, lipgloss.Center, lipgloss.Center, content)
}

/*
warning centers the current and required dimensions so users can understand
why the selected keyboard is not being rendered.
*/
func warning(tw, th, nw, nh int) string {
	header := lipgloss.NewStyle().Foreground(QuitColor).Render("Terminal size too small:")
	size := WarningStyle.Render(fmt.Sprintf("Width = %d  Height = %d", tw, th))
	need := WarningAccent.Render("Needed for current config:")
	needSize := WarningStyle.Render(fmt.Sprintf("Width = %d  Height = %d", nw, nh))

	lines := []string{header, size, "", need, needSize}
	return lipgloss.Place(tw, th, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n"))
}

/*
topBar renders lock and standard state beside the finger-color legend, using
the keyboard width to align both groups.
*/
func topBar(m Model, width int) string {
	/*
		legend pairs a finger name with its color so labels and markers are rendered
		from the same style definition.
	*/
	type legend struct {
		name  string
		style lipgloss.Style
	}

	items := []legend{
		{name: "pinky", style: FingerStyle[keyboard.Pinky]},
		{name: "ring", style: FingerStyle[keyboard.Ring]},
		{name: "middle", style: FingerStyle[keyboard.Middle]},
		{name: "index", style: FingerStyle[keyboard.Index]},
		{name: "thumb", style: FingerStyle[keyboard.Thumb]},
		{name: "any", style: FingerStyle[keyboard.Any]},
	}

	symbol := "•︎"

	sb := strings.Builder{}
	for _, legend := range items {
		fmt.Fprintf(&sb, "%s %s ", legend.style.Render(symbol), StatusBarStyle.Render(legend.name))
	}
	legends := sb.String()

	std := StatusBarStyle.Render(m.activeStandard)
	if m.locked {
		std = StatusBarStyle.Render("locked") + " " + StatusBarStyle.Render("•") + " " + std
	}

	sw := width - lipgloss.Width(legends) - lipgloss.Width(std)
	spacer := strings.Repeat(" ", max(0, sw))

	return lipgloss.JoinHorizontal(lipgloss.Bottom, std, spacer, legends)
}

/*
statusBar renders active size and layout information opposite the global key
bindings so the footer matches the keyboard width.
*/
func statusBar(m Model, width int) string {
	left := StatusBarStyle.Render(fmt.Sprintf("%d%%", m.activeSize))
	left += StatusBarStyle.Render(" • ")
	left += StatusBarStyle.Render(m.activeLayout)

	bindings := renderBindings(components.Commands)
	sw := width - lipgloss.Width(left) - lipgloss.Width(bindings)
	spacer := strings.Repeat(" ", max(0, sw))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, spacer, bindings)
}

/*
renderBindings formats the global help bindings from their definitions to
prevent footer labels from drifting away from configured keys.
*/
func renderBindings(c components.Bindings) string {
	parts := []string{
		StatusBarStyle.Render(c.HideKey.Help().Key) + " " + StatusBarStyle.Render(c.HideKey.Help().Desc),
		StatusBarStyle.Render(c.Quit.Help().Key) + " " + StatusBarStyle.Render(c.Quit.Help().Desc),
		StatusBarStyle.Render(c.KeyBindings.Help().Key) + " " + StatusBarStyle.Render(c.KeyBindings.Help().Desc),
	}

	return strings.Join(parts, StatusBarStyle.Render(" • "))
}

/*
keycastView renders recent non-modifier presses as centered key boxes, fitting
them to the terminal while optionally showing controls beneath them.
*/
func keycastView(m Model) string {
	tw, th := m.terminalWidth, m.terminalHeight
	if tw == 0 || th == 0 {
		return ""
	}

	now := time.Now()
	var entries []keycastEntry
	for _, e := range m.keycastKeys {
		if now.Sub(e.pressedAt) < 1500*time.Millisecond {
			entries = append(entries, e)
		}
	}

	labels := make([]string, len(entries))
	for i, e := range entries {
		labels[i] = e.label
	}
	labels = fitLabelsToWidth(labels, tw)

	var kept []keycastEntry
	for _, l := range labels {
		for _, e := range entries {
			if e.label == l {
				kept = append(kept, e)
				break
			}
		}
	}

	boxDraw := m.activeVisual == config.VisualBoxDraw
	row := keycastBoxRow(kept, m.keycastFingerColors, boxDraw)

	showBar := m.showAllInfo
	if !showBar {
		if row == "" {
			return lipgloss.Place(tw, th, lipgloss.Center, lipgloss.Center, "")
		}
		return lipgloss.Place(tw, th, lipgloss.Center, lipgloss.Center, row)
	}

	help := "v visual • h hide • m mode • q quit"
	if m.keycastMode {
		help = "v visual • f finger color • m mode • h hide •  q quit"
	}
	cmd := StatusBarStyle.Render(help)
	cmdLine := lipgloss.Place(tw, 1, lipgloss.Center, lipgloss.Center, cmd)

	availH := th - 2
	if row == "" {
		return lipgloss.Place(tw, availH, lipgloss.Center, lipgloss.Center, "") + "\n" + cmdLine
	}

	keyArea := lipgloss.Place(tw, availH, lipgloss.Center, lipgloss.Center, row)
	return keyArea + "\n" + cmdLine
}

/*
fitLabelsToWidth drops the oldest labels until their key boxes fit, preserving
the most recent keycast activity in narrow terminals.
*/
func fitLabelsToWidth(labels []string, maxWidth int) []string {
	if len(labels) == 0 {
		return nil
	}
	for len(labels) > 1 {
		tops := make([]string, len(labels))
		for i, l := range labels {
			w := lipgloss.Width(l)
			tops[i] = "," + strings.Repeat("-", w+2) + ","
		}
		if lipgloss.Width(strings.Join(tops, " ")) <= maxWidth {
			break
		}
		labels = labels[1:]
	}
	return labels
}

/*
keycastBoxRow converts keycast entries into one aligned row of ASCII or
box-drawing key outlines with optional finger coloring.
*/
func keycastBoxRow(entries []keycastEntry, useColors, boxDraw bool) string {
	if len(entries) == 0 {
		return ""
	}
	tops := make([]string, len(entries))
	mids := make([]string, len(entries))
	bots := make([]string, len(entries))
	for i, e := range entries {
		l := e.label
		w := lipgloss.Width(l)
		if boxDraw {
			if useColors {
				s := FingerStyle[e.finger]
				tops[i] = s.Render("╭" + strings.Repeat("─", w+2) + "╮")
				mids[i] = s.Render("│ " + l + " │")
				bots[i] = s.Render("╰" + strings.Repeat("─", w+2) + "╯")
			} else {
				tops[i] = "╭" + strings.Repeat("─", w+2) + "╮"
				mids[i] = "│ " + l + " │"
				bots[i] = "╰" + strings.Repeat("─", w+2) + "╯"
			}
		} else {
			if useColors {
				s := FingerStyle[e.finger]
				tops[i] = s.Render("," + strings.Repeat("-", w+2) + ",")
				mids[i] = s.Render("| " + l + " |")
				bots[i] = s.Render("'" + strings.Repeat("-", w+2) + "'")
			} else {
				tops[i] = "," + strings.Repeat("-", w+2) + ","
				mids[i] = "| " + l + " |"
				bots[i] = "'" + strings.Repeat("-", w+2) + "'"
			}
		}
	}
	return strings.Join(tops, " ") + "\n" + strings.Join(mids, " ") + "\n" + strings.Join(bots, " ")
}

/*
overlay composites an overlay onto a background by terminal display columns,
preserving ANSI styling and wide-character alignment around the replaced area.
*/
func overlay(bg string, ov string, x, y int) string {
	bgLines := strings.Split(bg, "\n")
	overlayLines := strings.Split(ov, "\n")

	for oy, ol := range overlayLines {
		by := y + oy
		if by < 0 || by >= len(bgLines) {
			continue
		}
		bl := bgLines[by]
		bgW := ansi.StringWidth(bl)
		w := ansi.StringWidth(ol)

		if x < 0 || x >= bgW {
			continue
		}

		prefix := ansi.Truncate(bl, x, "")
		pw := ansi.StringWidth(prefix)
		if pw < x {
			prefix += strings.Repeat(" ", x-pw)
		}

		var suffix string
		startCol := x + w
		if startCol < bgW {
			suffix = ansi.Cut(bl, startCol, bgW)
			sw := ansi.StringWidth(suffix)
			expected := bgW - startCol
			if sw > expected {
				suffix = ansi.Truncate(suffix, expected, "")
			} else if sw < expected {
				suffix += strings.Repeat(" ", expected-sw)
			}
		}
		bgLines[by] = prefix + ol + suffix
	}

	return strings.Join(bgLines, "\n")
}
