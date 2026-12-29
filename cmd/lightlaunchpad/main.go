package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/ui"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad: resolve working directory:", err)
		os.Exit(1)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	p := tea.NewProgram(ui.New(dir, home))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad:", err)
		os.Exit(1)
	}
}
