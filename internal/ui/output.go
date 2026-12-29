package ui

import (
	"strings"
	"time"
)

const maxOutputLines = 5000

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
