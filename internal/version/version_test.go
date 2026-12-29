package version

import (
	"strings"
	"testing"
)

func restore() {
	VersionName = ""
	VersionCode = ""
}

func TestReleaseLabel(t *testing.T) {
	t.Cleanup(restore)
	VersionName = "0.0.1"
	VersionCode = "42"
	if got := Name(); got != "0.0.1" {
		t.Errorf("Name() = %q", got)
	}
	if got := Label(); got != "v0.0.1 (42)" {
		t.Errorf("Label() = %q", got)
	}
	if !IsRelease() {
		t.Error("IsRelease() = false, want true")
	}
}

func TestReleaseLabelWithoutCode(t *testing.T) {
	t.Cleanup(restore)
	VersionName = "0.0.2"
	if got := Label(); got != "v0.0.2" {
		t.Errorf("Label() = %q", got)
	}
}

func TestDevBuild(t *testing.T) {
	t.Cleanup(restore)
	VersionName = ""
	VersionCode = ""
	if IsRelease() {
		t.Error("IsRelease() = true without injected version")
	}
	if !strings.HasPrefix(Name(), "dev") {
		t.Errorf("Name() = %q, want dev prefix", Name())
	}
	if strings.HasPrefix(Label(), "v") {
		t.Errorf("Label() = %q, dev build should not look like a release", Label())
	}
}
