package main

import (
	"fmt"
	"log"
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

	if path := os.Getenv("LLP_DEBUG"); path != "" {
		f, err := tea.LogToFile(path, "llp")
		if err != nil {
			fmt.Fprintln(os.Stderr, "lightlaunchpad: debug log:", err)
		} else {
			defer f.Close()
			log.Printf("starting in %s", dir)
		}
	}

	p := tea.NewProgram(ui.New(dir, home))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad:", err)
		os.Exit(1)
	}
}
