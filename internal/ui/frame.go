package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

const tabIndent = "    "

func sanitizeText(s string) string {
	if s == "" {
		return s
	}
	s = ansi.Strip(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteString(tabIndent)
		case r == '\n' || r == '\r':
			b.WriteByte(' ')
		case unicode.IsControl(r):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func finishFrame(content string, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := strings.Split(content, "\n")
	rows := make([]string, height)
	for i := range rows {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		rows[i] = finishFrameLine(line, width)
	}
	return strings.Join(rows, "\n")
}

func finishFrameLine(line string, width int) string {
	var b strings.Builder
	used := 0
	state := byte(0)
	parser := ansi.NewParser()
	for len(line) > 0 {
		seq, w, n, nextState := ansi.DecodeSequence(line, state, parser)
		if n <= 0 {
			break
		}
		line = line[n:]
		state = nextState

		if isSGR(seq) {
			b.WriteString(seq)
			continue
		}
		if seq == "\t" {
			if used >= width {
				break
			}
			spaces := min(len(tabIndent), width-used)
			b.WriteString(Fill.Render(strings.Repeat(" ", spaces)))
			used += spaces
			continue
		}
		if w <= 0 {
			if used > 0 && !isTerminalControl(seq) {
				b.WriteString(seq)
			}
			continue
		}
		if used+w > width {
			break
		}
		b.WriteString(seq)
		used += w
	}
	if used < width {
		b.WriteString(Fill.Render(strings.Repeat(" ", width-used)))
	}
	b.WriteString("\x1b[0m")
	return b.String()
}

func isTerminalControl(seq string) bool {
	if seq == "" {
		return true
	}
	if seq[0] == '\x1b' {
		return true
	}
	r, _ := utf8.DecodeRuneInString(seq)
	return unicode.IsControl(r)
}

func isSGR(seq string) bool {
	if len(seq) < 3 || seq[0] != '\x1b' || seq[1] != '[' || seq[len(seq)-1] != 'm' {
		return false
	}
	for _, r := range seq[2 : len(seq)-1] {
		if (r < '0' || r > '9') && r != ';' && r != ':' {
			return false
		}
	}
	return true
}
