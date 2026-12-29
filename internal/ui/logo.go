package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

type glyph [4]string

var glyphs = map[rune]glyph{
	'L': {"    ", "█   ", "█   ", "█▄▄▄"},
	'I': {"  ", "██", "██", "██"},
	'G': {"    ", "▄▀▀▀", "█ ▄▄", "▀▄▄█"},
	'H': {"    ", "█  █", "█▄▄█", "█  █"},
	'T': {"    ", "▀██▀", " ██ ", " ██ "},
	'A': {" ╲▄▀▄╱ ", " █● ●█ ", "▄█▄▄▄█▄", " █   █ "},
	'U': {"    ", "█  █", "█  █", "▀▄▄▀"},
	'N': {"    ", "█▄ █", "█ ▀█", "█  █"},
	'C': {"    ", "▄▀▀▀", "█   ", "▀▄▄▄"},
	'P': {"    ", "█▀▀▄", "█▄▄▀", "█   "},
	'D': {"    ", "█▀▀▄", "█  █", "█▄▄▀"},
}

var androidHead = [3]string{
	"╲▄▄▄╱",
	"▐● ●▌",
	"▀▀▀▀▀",
}

var wordmarkWords = []string{"LIGHT", "LAUNCHPAD"}

const (
	wordmarkLetterGap = " "
	wordmarkWordGap   = "   "
)

func AndroidHead() string {
	return strings.Join(androidHead[:], "\n")
}

func Wordmark() string {
	return renderWordmark(func(_ int, ch rune) lipgloss.Style {
		if ch == 'A' {
			return AccentText
		}
		return WordmarkStyle
	})
}

func renderWordmark(styleFor func(index int, ch rune) lipgloss.Style) string {
	var lines [4]strings.Builder
	letter := 0

	for wi, word := range wordmarkWords {
		if wi > 0 {
			for r := range lines {
				lines[r].WriteString(wordmarkWordGap)
			}
		}
		for ci, ch := range word {
			if ci > 0 {
				for r := range lines {
					lines[r].WriteString(wordmarkLetterGap)
				}
			}
			style := styleFor(letter, ch)
			g := glyphs[ch]
			for r := range lines {
				lines[r].WriteString(style.Render(g[r]))
			}
			letter++
		}
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		lines[0].String(),
		lines[1].String(),
		lines[2].String(),
		lines[3].String(),
	)
}

func wordmarkLetterCount() int {
	total := 0
	for _, word := range wordmarkWords {
		total += len([]rune(word))
	}
	return total
}

func WordmarkWidth() int {
	total := 0
	for wi, word := range wordmarkWords {
		if wi > 0 {
			total += len(wordmarkWordGap)
		}
		for ci, ch := range word {
			if ci > 0 {
				total += len(wordmarkLetterGap)
			}
			total += len([]rune(glyphs[ch][0]))
		}
	}
	return total
}
