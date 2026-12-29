package ui

import (
	"strings"
	"time"
)

const maxOutputLines = 5000

func outputStyledLines(lines []string) []string {
	styled := make([]string, len(lines))
	inWrong := false
	for i, line := range lines {
		line = sanitizeText(line)
		trimmed := strings.TrimSpace(line)
		if strings.Contains(line, "What went wrong") {
			inWrong = true
		} else if inWrong && strings.HasPrefix(trimmed, "* ") {
			inWrong = false
		}
		switch {
		case inWrong:
			styled[i] = ErrorText.Render(line)
		case strings.HasPrefix(line, "$ "):
			styled[i] = AccentText.Render(line)
		default:
			styled[i] = PanelText.Render(line)
		}
	}
	return styled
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
