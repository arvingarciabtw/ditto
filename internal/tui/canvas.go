package tui

import (
	"image/color"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func paintCanvas(content string, width, height int, background, foreground color.Color) string {
	if background == nil || width <= 0 || height <= 0 {
		return content
	}
	bg := ansi.Style{}.BackgroundColor(background).String()
	fg := ""
	if foreground != nil {
		fg = ansi.Style{}.ForegroundColor(foreground).String()
	}
	lines := strings.Split(content, "\n")
	painted := make([]string, height)
	for y := range height {
		line := ""
		if y < len(lines) {
			line = lines[y]
		}
		painted[y] = paintCanvasLine(line, width, fg, bg)
	}
	return strings.Join(painted, "\n")
}

func paintCanvasLine(line string, width int, fg, bg string) string {
	line = ansi.Truncate(line, width, "")
	var b strings.Builder
	b.WriteString(fg)
	b.WriteString(bg)
	for i := 0; i < len(line); {
		if line[i] != '\x1b' {
			b.WriteByte(line[i])
			i++
			continue
		}
		end := ansiSequenceEnd(line, i)
		seq := line[i:end]
		b.WriteString(seq)
		restoreFg, restoreBg := sgrCanvasRestore(seq)
		if restoreFg {
			b.WriteString(fg)
		}
		if restoreBg {
			b.WriteString(bg)
		}
		i = end
	}
	if w := ansi.StringWidth(line); w < width {
		b.WriteString(strings.Repeat(" ", width-w))
	}
	b.WriteString(ansi.ResetStyle)
	return b.String()
}

func ansiSequenceEnd(s string, start int) int {
	if start+1 >= len(s) {
		return len(s)
	}
	switch s[start+1] {
	case '[':
		for i := start + 2; i < len(s); i++ {
			if s[i] >= 0x40 && s[i] <= 0x7e {
				return i + 1
			}
		}
		return len(s)
	case ']', 'P', 'X', '^', '_':
		for i := start + 2; i < len(s); i++ {
			if s[i] == '\a' {
				return i + 1
			}
			if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
		}
		return len(s)
	default:
		return start + 2
	}
}

func sgrCanvasRestore(seq string) (restoreFg, restoreBg bool) {
	if !strings.HasPrefix(seq, "\x1b[") || !strings.HasSuffix(seq, "m") {
		return false, false
	}
	body := seq[2 : len(seq)-1]
	if body == "" {
		return true, true
	}
	fields := strings.Split(body, ";")
	for i := 0; i < len(fields); i++ {
		if fields[i] == "" {
			restoreFg, restoreBg = true, true
			continue
		}
		code, err := strconv.Atoi(fields[i])
		if err != nil {
			continue
		}
		switch {
		case code == 0:
			restoreFg, restoreBg = true, true
		case code == 39:
			restoreFg = true
		case code >= 30 && code <= 37, code >= 90 && code <= 97:
			restoreFg = false
		case code == 38:
			restoreFg = false
			i = sgrColorEnd(fields, i)
		case code == 49:
			restoreBg = true
		case code == 48:
			restoreBg = true
			i = sgrColorEnd(fields, i)
		case code >= 40 && code <= 47, code >= 100 && code <= 107:
			restoreBg = true
		}
	}
	return restoreFg, restoreBg
}

func sgrColorEnd(fields []string, start int) int {
	if start+1 >= len(fields) {
		return start
	}
	mode, err := strconv.Atoi(fields[start+1])
	if err != nil {
		return start + 1
	}
	switch mode {
	case 2:
		return start + 4
	case 5:
		return start + 2
	default:
		return start + 1
	}
}
