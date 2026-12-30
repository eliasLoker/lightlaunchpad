package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"lightlaunchpad/internal/version"
)

const (
	splashFrameInterval = 70 * time.Millisecond
	splashFrameCount    = 11
	splashHold          = 500 * time.Millisecond
	splashDuration      = splashFrameInterval*(splashFrameCount-1) + splashHold

	splashSweepStart    = 1
	splashSweepSpan     = 6
	splashRuleStart     = 4
	splashMetaStart     = 7
	splashSettleFrame   = 9
	splashRuleMaxWidth  = 33
	splashWideMinHeight = 11
)

type splashTickMsg struct{}

func splashTickCmd(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return splashTickMsg{}
	})
}

func clampSplashFrame(frame int) int {
	if frame < 0 {
		return 0
	}
	if frame >= splashFrameCount {
		return splashFrameCount - 1
	}
	return frame
}

func renderSplash(w, h, frame int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	frame = clampSplashFrame(frame)
	return finishFrame(lipgloss.Place(
		w, h,
		lipgloss.Center, lipgloss.Center,
		splashContent(w, h, frame),
		lipgloss.WithWhitespaceStyle(Fill),
	), w, h)
}

func splashContent(w, h, frame int) string {
	inline := splashInlineBrand(frame)
	title := splashTitle(frame)

	switch {
	case w >= WordmarkWidth() && h >= splashWideMinHeight:
		return splashLayout(splashWideBrand(frame), w, frame, true, true)
	case lipgloss.Width(inline) <= w && h >= 6:
		return splashLayout(inline, w, frame, true, true)
	case lipgloss.Width(inline) <= w && h >= 4:
		return splashLayout(inline, w, frame, false, h >= 5)
	case h >= 2:
		return splashLayout(title, w, frame, false, h >= 4)
	default:
		return lipgloss.PlaceHorizontal(w, lipgloss.Center, splashMeta(w, frame), lipgloss.WithWhitespaceStyle(Fill))
	}
}

func splashLayout(brand string, w, frame int, withRule, withGap bool) string {
	meta := splashMeta(w, frame)
	blockW := max(lipgloss.Width(brand), lipgloss.Width(meta))
	parts := []string{
		lipgloss.PlaceHorizontal(blockW, lipgloss.Center, brand, lipgloss.WithWhitespaceStyle(Fill)),
	}
	if withGap {
		parts = append(parts, Fill.Render(strings.Repeat(" ", blockW)))
	}
	if withRule {
		parts = append(parts, splashRule(blockW, frame))
	}
	parts = append(parts, lipgloss.PlaceHorizontal(blockW, lipgloss.Center, meta, lipgloss.WithWhitespaceStyle(Fill)))
	return strings.Join(parts, "\n")
}

func splashWideBrand(frame int) string {
	return lipgloss.JoinVertical(
		lipgloss.Center,
		splashMark(frame),
		Fill.Render(strings.Repeat(" ", WordmarkWidth())),
		splashWordmark(frame),
	)
}

func splashInlineBrand(frame int) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		splashMark(frame),
		Fill.Render(" "),
		splashTitle(frame),
	)
}

func splashMark(frame int) string {
	style := Mark
	switch frame {
	case 0:
		style = DimText
	case 1:
		style = GlowText
	}
	return style.Render(AndroidHead())
}

func splashWordmark(frame int) string {
	total := wordmarkLetterCount()
	return renderWordmark(func(index int, ch rune) lipgloss.Style {
		final := WordmarkStyle
		if ch == 'A' {
			final = AccentText
		}
		return splashLetterStyle(index, total, frame, final)
	})
}

func splashTitle(frame int) string {
	runes := []rune(AppName)
	var b strings.Builder
	for i, r := range runes {
		b.WriteString(splashLetterStyle(i, len(runes), frame, Title).Render(string(r)))
	}
	return b.String()
}

func splashLetterStyle(index, count, frame int, final lipgloss.Style) lipgloss.Style {
	onset := splashSweepStart + index*splashSweepSpan/max(count-1, 1)
	switch {
	case frame < onset:
		return DimText
	case frame <= onset+1:
		return GlowText
	default:
		return final
	}
}

func splashRule(blockW, frame int) string {
	maxWidth := min(blockW, splashRuleMaxWidth)
	steps := splashSettleFrame - splashRuleStart + 1
	progress := min(max(frame-splashRuleStart+1, 0), steps)
	lit := maxWidth * progress / steps
	line := AccentText.Render(strings.Repeat("─", lit)) +
		Fill.Render(strings.Repeat(" ", maxWidth-lit))
	return lipgloss.PlaceHorizontal(blockW, lipgloss.Center, line, lipgloss.WithWhitespaceStyle(Fill))
}

func splashMeta(w, frame int) string {
	textStyle := DimText
	if frame >= splashMetaStart {
		textStyle = Hint
	}

	label := version.Label()
	plain := label + "  ·  " + actionSyncName + " · " + actionBuildName + " · " + actionRunName
	if lipgloss.Width(plain) > w {
		return textStyle.Render(label)
	}
	return textStyle.Render(label) +
		DimText.Render("  ·  ") +
		textStyle.Render(actionSyncName) +
		DimText.Render(" · ") +
		textStyle.Render(actionBuildName) +
		DimText.Render(" · ") +
		textStyle.Render(actionRunName)
}
