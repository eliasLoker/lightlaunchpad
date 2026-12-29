package clipboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const BackendTmux = "tmux"

var ErrUnavailable = errors.New("no clipboard backend available")

type Command struct {
	Name string
	Args []string
}

func (c Command) String() string {
	return strings.Join(append([]string{c.Name}, c.Args...), " ")
}

func (c Command) copy(text string) error {
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", c, err)
	}
	return nil
}

func Candidates(goos string, getenv func(string) string, lookPath func(string) (string, error)) []Command {
	available := func(name string) bool {
		_, err := lookPath(name)
		return err == nil
	}

	var candidates []Command
	add := func(name string, args ...string) {
		if available(name) {
			candidates = append(candidates, Command{Name: name, Args: args})
		}
	}

	switch goos {
	case "darwin":
		add("pbcopy")
	case "linux":
		if getenv("WSL_DISTRO_NAME") != "" {
			add("clip.exe")
		}
		if getenv("WAYLAND_DISPLAY") != "" {
			add("wl-copy")
		}
		if getenv("DISPLAY") != "" {
			add("xclip", "-selection", "clipboard")
			add("xsel", "--clipboard", "--input")
		}
	}
	if getenv("TMUX") != "" {
		add(BackendTmux, "load-buffer", "-")
	}
	return candidates
}

func Copy(text string) (Command, error) {
	return copyText(text, runtime.GOOS, os.Getenv, exec.LookPath, Command.copy)
}

func copyText(
	text, goos string,
	getenv func(string) string,
	lookPath func(string) (string, error),
	run func(Command, string) error,
) (Command, error) {
	candidates := Candidates(goos, getenv, lookPath)
	if len(candidates) == 0 {
		return Command{}, ErrUnavailable
	}

	var errs []error
	for _, candidate := range candidates {
		if err := run(candidate, text); err != nil {
			errs = append(errs, err)
			continue
		}
		return candidate, nil
	}
	return Command{}, fmt.Errorf("copy to clipboard: %w", errors.Join(errs...))
}
