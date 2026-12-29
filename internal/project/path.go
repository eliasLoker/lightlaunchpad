package project

import (
	"path/filepath"
	"strings"
)

const ellipsis = "…"

func ShortPath(dir, home string, maxWidth int) string {
	if dir == "" {
		return ""
	}

	dir = filepath.Clean(dir)
	if home != "" {
		home = filepath.Clean(home)
	}

	display := dir
	if home != "" {
		switch {
		case dir == home:
			display = "~"
		case strings.HasPrefix(dir, home+string(filepath.Separator)):
			display = "~" + dir[len(home):]
		}
	}

	if maxWidth <= 0 || runeLen(display) <= maxWidth {
		return display
	}

	sep := string(filepath.Separator)
	parts := strings.Split(display, sep)
	base := parts[len(parts)-1]

	short := ellipsis + sep + base
	if runeLen(short) > maxWidth {
		keep := maxWidth - runeLen(ellipsis)
		if keep <= 0 {
			return ellipsis
		}
		return ellipsis + tail(base, keep)
	}

	for i := len(parts) - 2; i >= 0; i-- {
		if parts[i] == "" {
			continue
		}
		candidate := ellipsis + sep + strings.Join(parts[i:], sep)
		if runeLen(candidate) > maxWidth {
			break
		}
		short = candidate
	}

	return short
}

func runeLen(s string) int {
	return len([]rune(s))
}

func tail(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}
