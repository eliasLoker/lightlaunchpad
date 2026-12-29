package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

const maxOutputLines = 5000

func outputStyledLines(lines []string) []string {
	return outputStyledLinesWidth(lines, 0)
}

func outputStyledLinesWidth(lines []string, width int) []string {
	styled := make([]string, 0, len(lines))
	inWrong := false
	for _, line := range lines {
		line = sanitizeText(line)
		trimmed := strings.TrimSpace(line)
		if strings.Contains(line, "What went wrong") {
			inWrong = true
		} else if inWrong && strings.HasPrefix(trimmed, "* ") {
			inWrong = false
		}
		for _, row := range wrapOutputLine(line, width) {
			switch {
			case inWrong:
				styled = append(styled, ErrorText.Render(row))
			case strings.HasPrefix(line, "$ "):
				styled = append(styled, AccentText.Render(row))
			default:
				styled = append(styled, PanelText.Render(row))
			}
		}
	}
	return styled
}

func wrapOutputLine(line string, width int) []string {
	if width <= 0 || ansi.StringWidth(line) <= width {
		return []string{line}
	}
	return strings.Split(ansi.Wrap(line, width, ""), "\n")
}

func failureReason(lines []string) string {
	for i, line := range lines {
		if !strings.Contains(line, "What went wrong") {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			trimmed := strings.TrimSpace(lines[j])
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "*") {
				break
			}
			return sanitizeText(trimmed)
		}
	}
	return ""
}

func shortDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(10 * time.Millisecond).String()
	}
	return d.Round(100 * time.Millisecond).String()
}
