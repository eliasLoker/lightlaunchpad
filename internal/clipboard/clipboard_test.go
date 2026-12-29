package clipboard

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func lookup(names ...string) func(string) (string, error) {
	found := map[string]bool{}
	for _, name := range names {
		found[name] = true
	}
	return func(name string) (string, error) {
		if found[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func commandNames(commands []Command) []string {
	names := make([]string, len(commands))
	for i, command := range commands {
		names[i] = command.String()
	}
	return names
}

func TestCandidates(t *testing.T) {
	tests := []struct {
		name   string
		goos   string
		env    map[string]string
		tools  []string
		wanted []string
	}{
		{
			name:   "macOS uses pbcopy",
			goos:   "darwin",
			tools:  []string{"pbcopy"},
			wanted: []string{"pbcopy"},
		},
		{
			name:   "X11 falls back from xclip to xsel",
			goos:   "linux",
			env:    map[string]string{"DISPLAY": ":0"},
			tools:  []string{"xclip", "xsel"},
			wanted: []string{"xclip -selection clipboard", "xsel --clipboard --input"},
		},
		{
			name:   "Wayland prefers wl-copy",
			goos:   "linux",
			env:    map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"},
			tools:  []string{"wl-copy", "xclip"},
			wanted: []string{"wl-copy", "xclip -selection clipboard"},
		},
		{
			name:   "X11 without display is skipped",
			goos:   "linux",
			env:    map[string]string{"WAYLAND_DISPLAY": "wayland-0"},
			tools:  []string{"xclip", "xsel"},
			wanted: nil,
		},
		{
			name:   "WSL uses clip.exe",
			goos:   "linux",
			env:    map[string]string{"WSL_DISTRO_NAME": "Ubuntu"},
			tools:  []string{"clip.exe", "wl-copy"},
			wanted: []string{"clip.exe"},
		},
		{
			name:   "tmux buffer is a fallback",
			goos:   "linux",
			env:    map[string]string{"TMUX": "/tmp/tmux-1000/default,1,0"},
			tools:  []string{"tmux"},
			wanted: []string{"tmux load-buffer -"},
		},
		{
			name:   "native backend is tried before tmux",
			goos:   "darwin",
			env:    map[string]string{"TMUX": "/tmp/tmux-1000/default,1,0"},
			tools:  []string{"pbcopy", "tmux"},
			wanted: []string{"pbcopy", "tmux load-buffer -"},
		},
		{
			name: "no backend",
			goos: "linux",
			env:  map[string]string{"DISPLAY": ":0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := commandNames(Candidates(tt.goos, env(tt.env), lookup(tt.tools...)))
			if strings.Join(got, "|") != strings.Join(tt.wanted, "|") {
				t.Errorf("candidates = %v, want %v", got, tt.wanted)
			}
		})
	}
}

func TestCopyTextFallsBackToNextCandidate(t *testing.T) {
	var tried []string
	text := "curl -fsSL install.sh | sh"
	command, err := copyText(
		text,
		"linux",
		env(map[string]string{"DISPLAY": ":0"}),
		lookup("xclip", "xsel"),
		func(candidate Command, got string) error {
			tried = append(tried, candidate.Name)
			if got != text {
				t.Errorf("stdin = %q, want %q", got, text)
			}
			if candidate.Name == "xclip" {
				return errors.New("cannot open display")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("copyText returned error: %v", err)
	}
	if command.Name != "xsel" {
		t.Errorf("backend = %q, want xsel", command.Name)
	}
	if strings.Join(tried, ",") != "xclip,xsel" {
		t.Errorf("tried = %v, want xclip then xsel", tried)
	}
}

func TestCopyTextReportsAllFailures(t *testing.T) {
	var tried int
	_, err := copyText(
		"command",
		"linux",
		env(map[string]string{"DISPLAY": ":0"}),
		lookup("xclip", "xsel"),
		func(Command, string) error {
			tried++
			return errors.New("copy failed")
		},
	)
	if err == nil {
		t.Fatal("copyText should fail when all candidates fail")
	}
	if tried != 2 {
		t.Errorf("tried %d candidates, want 2", tried)
	}
}

func TestCopyTextWithoutCandidates(t *testing.T) {
	_, err := copyText("command", "linux", env(nil), lookup(), func(Command, string) error {
		t.Fatal("should not run a command without candidates")
		return nil
	})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}

func TestCommandCopyUsesStdin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clipboard.txt")
	command := Command{Name: "sh", Args: []string{"-c", `cat > "$1"`, "sh", path}}
	if err := command.copy("update command"); err != nil {
		t.Fatalf("copy failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read clipboard file: %v", err)
	}
	if string(data) != "update command" {
		t.Errorf("stdin = %q, want update command", data)
	}
}
