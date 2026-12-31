package androidcli

import (
	"context"
	"errors"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const DocsURL = "https://developer.android.com/cli"

type Status string

const (
	StatusMissing     Status = "missing"
	StatusFound       Status = "found"
	StatusUnsupported Status = "unsupported"
)

type Report struct {
	Status  Status
	Path    string
	Version string
	OS      string
	Arch    string
}

type Env struct {
	LookPath func(string) (string, error)
	Run      func(path string, args ...string) (string, error)
	GOOS     string
	GOARCH   string
}

const probeTimeout = 15 * time.Second

func OSEnv() Env {
	return Env{
		LookPath: exec.LookPath,
		Run:      runCommand,
		GOOS:     runtime.GOOS,
		GOARCH:   runtime.GOARCH,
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
	report := Report{Status: StatusMissing, OS: env.GOOS, Arch: env.GOARCH}
	if env.LookPath == nil {
		return report
	}
	path, err := env.LookPath("android")
	if err != nil || path == "" {
		return report
	}
	report.Status = StatusFound
	report.Path = path
	if env.Run == nil {
		report.Status = StatusUnsupported
		return report
	}
	out, err := env.Run(path, "--no-metrics", "--version")
	if err != nil {
		report.Status = StatusUnsupported
		return report
	}
	version := ParseVersion(out)
	report.Version = version
	if !SupportedVersion(version) {
		report.Status = StatusUnsupported
	}
	return report
}

func ParseVersion(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if _, _, ok := versionNumbers(line); ok {
			return line
		}
	}
	return ""
}

var versionPattern = regexp.MustCompile(`^(\d+)\.(\d+)`)

func versionNumbers(version string) (int, int, bool) {
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(version))
	if match == nil {
		return 0, 0, false
	}
	major, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, 0, false
	}
	minor, err := strconv.Atoi(match[2])
	if err != nil {
		return 0, 0, false
	}
	return major, minor, true
}

func SupportedVersion(version string) bool {
	major, minor, ok := versionNumbers(version)
	if !ok {
		return false
	}
	return major > 1 || (major == 1 && minor >= 1)
}

func InstallHint(goos, goarch string) string {
	switch goos {
	case "darwin":
		if goarch == "arm64" {
			return "curl -fsSL https://dl.google.com/android/cli/latest/darwin_arm64/install.sh | bash"
		}
		return "curl -fsSL https://dl.google.com/android/cli/latest/darwin_x86_64/install.sh | bash"
	case "linux":
		if goarch == "arm64" {
			return "curl -fsSL https://dl.google.com/android/cli/latest/linux_arm64/install.sh | bash"
		}
		return "curl -fsSL https://dl.google.com/android/cli/latest/linux_x86_64/install.sh | bash"
	case "windows":
		return `curl -fsSL https://dl.google.com/android/cli/latest/windows_x86_64/install.cmd -o "%TEMP%\i.cmd" && "%TEMP%\i.cmd"`
	default:
		return "Install Android CLI from " + DocsURL
	}
}
