package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func findScenario(value string) (int, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return 1, true
	}
	if n, err := strconv.Atoi(value); err == nil {
		idx := n - 1
		if idx >= 0 && idx < len(scenarioNames) {
			return idx, true
		}
		return 0, false
	}
	for i, name := range scenarioNames {
		if name == value {
			return i, true
		}
	}
	return 0, false
}

func main() {
	scenario := flag.String("scenario", "steady", "scenario name or 1-based number")
	list := flag.Bool("list", false, "list scenarios")
	flag.Parse()

	if *list {
		for i, name := range scenarioNames {
			fmt.Printf("%d  %-18s %s\n", i+1, name, scenarioDescriptions[i])
		}
		return
	}
	idx, ok := findScenario(*scenario)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown scenario %q\n\n", *scenario)
		for i, name := range scenarioNames {
			fmt.Printf("%d  %-18s %s\n", i+1, name, scenarioDescriptions[i])
		}
		os.Exit(1)
	}
	m := newModel(idx)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "llp-ui-spike:", err)
		os.Exit(1)
	}
}
