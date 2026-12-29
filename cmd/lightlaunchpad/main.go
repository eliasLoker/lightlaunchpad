// Command lightlaunchpad is a terminal launchpad for Android projects:
// sync, build, install and launch without opening Android Studio.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/ui"
)

func main() {
	p := tea.NewProgram(ui.New())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad:", err)
		os.Exit(1)
	}
}
