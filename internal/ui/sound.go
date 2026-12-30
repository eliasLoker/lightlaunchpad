package ui

import (
	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/sound"
)

func (m *Model) toggleSound() {
	m.soundMuted = !m.soundMuted
}

func (m Model) soundCmd(kind sound.Kind) tea.Cmd {
	if m.soundMuted || m.playSound == nil {
		return nil
	}
	play := m.playSound
	return func() tea.Msg {
		_ = play(kind)
		return nil
	}
}

func (m Model) completionSound(status actionStatus) tea.Cmd {
	switch status {
	case actionSuccess:
		return m.soundCmd(sound.KindSuccess)
	case actionFailure:
		return m.soundCmd(sound.KindError)
	}
	return nil
}
