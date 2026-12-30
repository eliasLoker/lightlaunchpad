package androidcli

import (
	"os/exec"
	"runtime"
)

const DocsURL = "https://developer.android.com/cli"

type Status string

const (
	StatusMissing Status = "missing"
	StatusFound   Status = "found"
)

type Report struct {
	Status Status
	Path   string
	OS     string
	Arch   string
}

type Env struct {
	LookPath func(string) (string, error)
	GOOS     string
	GOARCH   string
}

func OSEnv() Env {
	return Env{
		LookPath: exec.LookPath,
		GOOS:     runtime.GOOS,
		GOARCH:   runtime.GOARCH,
	}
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
	return report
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
