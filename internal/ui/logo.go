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
	var lines [4]strings.Builder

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
			style := WordmarkStyle
			if ch == 'A' {
				style = AccentText
			}
			g := glyphs[ch]
			for r := range lines {
				lines[r].WriteString(style.Render(g[r]))
			}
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
