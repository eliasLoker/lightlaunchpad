package main

import (
	"fmt"
	"io"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/ui"
)

func setupLogging(path string) (*os.File, error) {
	log.SetOutput(io.Discard)
	if path == "" {
		return nil, nil
	}
	return tea.LogToFile(path, "llp")
}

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

	f, err := setupLogging(os.Getenv("LLP_DEBUG"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad: debug log:", err)
	} else if f != nil {
		defer f.Close()
		log.Printf("starting in %s", dir)
	}

	p := tea.NewProgram(ui.New(dir, home))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad:", err)
		os.Exit(1)
	}
}
