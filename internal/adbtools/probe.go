package adbtools

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const DocsURL = "https://developer.android.com/tools/releases/platform-tools"

type Status string

const (
	StatusMissing Status = "missing"
	StatusFound   Status = "found"
)

type Report struct {
	Status      Status
	Path        string
	Version     string
	OS          string
	Arch        string
	InstallHint string
	DocsURL     string
}

type Env struct {
	Path   string
	Run    func(path string, args ...string) (string, error)
	GOOS   string
	GOARCH string
}

const probeTimeout = 15 * time.Second

func OSEnv(adbPath string) Env {
	return Env{
		Path:   adbPath,
		Run:    runCommand,
		GOOS:   runtime.GOOS,
		GOARCH: runtime.GOARCH,
	}
}

func runCommand(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if reason := strings.TrimSpace(string(exitErr.Stderr)); reason != "" {
				return string(out), errors.New(reason)
			}
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return string(out), errors.New("command timed out")
		}
		return string(out), err
	}
	return string(out), nil
}

func Detect(env Env) Report {
	report := Report{
		Status:      StatusMissing,
		Path:        env.Path,
		OS:          env.GOOS,
		Arch:        env.GOARCH,
		InstallHint: InstallHint(env.GOOS),
		DocsURL:     DocsURL,
	}
	if strings.TrimSpace(env.Path) == "" {
		report.Path = ""
		return report
	}
	report.Status = StatusFound
	if env.Run == nil {
		return report
	}
	out, err := env.Run(env.Path, "version")
	if err != nil {
		return report
	}
	report.Version = ParseVersion(out)
	return report
}

func ParseVersion(output string) string {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Version ") {
			if version := strings.TrimSpace(strings.TrimPrefix(line, "Version ")); version != "" {
				return version
			}
		}
	}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}

func InstallHint(goos string) string {
	switch goos {
	case "darwin":
		return "brew install --cask android-platform-tools"
	case "linux":
		return "Install Android SDK Platform-Tools or run sudo apt install adb"
	case "windows":
		return "Install Android SDK Platform-Tools and add platform-tools to PATH"
	default:
		return "Install Android SDK Platform-Tools"
	}
}
