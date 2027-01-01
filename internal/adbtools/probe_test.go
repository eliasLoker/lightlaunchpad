package adbtools

import (
	"errors"
	"strings"
	"testing"
)

func TestDetectMissing(t *testing.T) {
	report := Detect(Env{GOOS: "linux", GOARCH: "amd64"})
	if report.Status != StatusMissing {
		t.Fatalf("status = %q, want %q", report.Status, StatusMissing)
	}
	if report.Path != "" || report.Version != "" {
		t.Fatalf("missing report path/version = %q/%q", report.Path, report.Version)
	}
	if report.InstallHint != InstallHint("linux") || report.DocsURL != DocsURL {
		t.Fatalf("missing report metadata = %+v", report)
	}
	if report.OS != "linux" || report.Arch != "amd64" {
		t.Fatalf("os/arch = %q/%q", report.OS, report.Arch)
	}
}

func TestDetectFound(t *testing.T) {
	report := Detect(Env{
		Path: "/sdk/platform-tools/adb",
		Run: func(path string, args ...string) (string, error) {
			if path != "/sdk/platform-tools/adb" {
				t.Fatalf("ran %q", path)
			}
			if strings.Join(args, " ") != "version" {
				t.Fatalf("args = %v, want version", args)
			}
			return "Android Debug Bridge version 1.0.41\nVersion 35.0.2-12147458\nInstalled as /sdk/platform-tools/adb\n", nil
		},
		GOOS:   "darwin",
		GOARCH: "arm64",
	})
	if report.Status != StatusFound {
		t.Fatalf("status = %q, want %q", report.Status, StatusFound)
	}
	if report.Path != "/sdk/platform-tools/adb" {
		t.Fatalf("path = %q", report.Path)
	}
	if report.Version != "35.0.2-12147458" {
		t.Fatalf("version = %q", report.Version)
	}
	if report.InstallHint != InstallHint("darwin") || report.DocsURL != DocsURL {
		t.Fatalf("metadata = %+v", report)
	}
}

func TestDetectFoundWithoutVersionCommandSuccess(t *testing.T) {
	report := Detect(Env{
		Path: "/sdk/platform-tools/adb",
		Run:  func(string, ...string) (string, error) { return "", errors.New("failed") },
	})
	if report.Status != StatusFound {
		t.Fatalf("status = %q, want %q", report.Status, StatusFound)
	}
	if report.Path != "/sdk/platform-tools/adb" || report.Version != "" {
		t.Fatalf("report = %+v", report)
	}
}

func TestParseVersion(t *testing.T) {
	cases := map[string]string{
		"Android Debug Bridge version 1.0.41\nVersion 35.0.2-12147458\n": "35.0.2-12147458",
		"Android Debug Bridge version 1.0.41\n":                          "Android Debug Bridge version 1.0.41",
		"\nVersion 1.0.40\n":                                             "1.0.40",
		"":                                                               "",
		"   \n\t\n":                                                      "",
	}
	for input, want := range cases {
		if got := ParseVersion(input); got != want {
			t.Errorf("ParseVersion(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestInstallHintPerOS(t *testing.T) {
	cases := []struct {
		goos string
		want string
	}{
		{"darwin", "brew"},
		{"linux", "platform-tools"},
		{"windows", "platform-tools"},
		{"plan9", "platform-tools"},
	}
	for _, tc := range cases {
		if got := InstallHint(tc.goos); !strings.Contains(strings.ToLower(got), strings.ToLower(tc.want)) {
			t.Errorf("InstallHint(%q) = %q, want %q", tc.goos, got, tc.want)
		}
	}
	if DocsURL == "" || !strings.HasPrefix(DocsURL, "https://") {
		t.Fatalf("DocsURL = %q", DocsURL)
	}
}
