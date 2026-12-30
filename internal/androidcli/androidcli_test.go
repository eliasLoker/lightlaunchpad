package androidcli

import (
	"errors"
	"strings"
	"testing"
)

func TestDetectMissing(t *testing.T) {
	report := Detect(Env{
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
		GOOS:     "darwin",
		GOARCH:   "arm64",
	})
	if report.Status != StatusMissing {
		t.Fatalf("status = %q, want %q", report.Status, StatusMissing)
	}
	if report.Path != "" {
		t.Fatalf("path = %q, want empty", report.Path)
	}
	if report.OS != "darwin" || report.Arch != "arm64" {
		t.Fatalf("os/arch = %q/%q, want darwin/arm64", report.OS, report.Arch)
	}
}

func TestDetectFound(t *testing.T) {
	report := Detect(Env{
		LookPath: func(name string) (string, error) {
			if name != "android" {
				t.Fatalf("looked up %q, want android", name)
			}
			return "/usr/local/bin/android", nil
		},
		GOOS:   "linux",
		GOARCH: "amd64",
	})
	if report.Status != StatusFound {
		t.Fatalf("status = %q, want %q", report.Status, StatusFound)
	}
	if report.Path != "/usr/local/bin/android" {
		t.Fatalf("path = %q", report.Path)
	}
}

func TestDetectEmptyLookPath(t *testing.T) {
	report := Detect(Env{LookPath: func(string) (string, error) { return "", nil }})
	if report.Status != StatusMissing {
		t.Fatalf("status = %q, want %q", report.Status, StatusMissing)
	}
}

func TestInstallHintPerOS(t *testing.T) {
	cases := []struct {
		goos   string
		goarch string
		want   string
	}{
		{"darwin", "arm64", "darwin_arm64"},
		{"darwin", "amd64", "darwin_x86_64"},
		{"linux", "arm64", "linux_arm64"},
		{"linux", "amd64", "linux_x86_64"},
		{"windows", "amd64", "windows_x86_64"},
		{"plan9", "amd64", DocsURL},
	}
	for _, tc := range cases {
		if got := InstallHint(tc.goos, tc.goarch); !strings.Contains(got, tc.want) {
			t.Errorf("InstallHint(%s, %s) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}
