package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInstallCommandPerOS(t *testing.T) {
	for _, goos := range []string{"darwin", "linux"} {
		command := InstallCommand(goos)
		if !strings.HasPrefix(command, "curl -fsSL ") || !strings.Contains(command, "/install.sh | sh") {
			t.Errorf("%s command = %q", goos, command)
		}
	}
	command := InstallCommand("windows")
	if !strings.HasPrefix(command, "powershell ") || !strings.Contains(command, "/install.ps1") {
		t.Errorf("windows command = %q", command)
	}
	if strings.Contains(command, "install.sh") {
		t.Errorf("windows command should use install.ps1: %q", command)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"0.0.1", "0.0.1", 0},
		{"0.0.2", "0.0.1", 1},
		{"0.0.1", "0.0.2", -1},
		{"0.0.10", "0.0.9", 1},
		{"0.1.0", "0.0.9", 1},
		{"1.0.0", "0.9.9", 1},
		{"v0.0.2", "0.0.1", 1},
		{"0.0.2-rc.1", "0.0.1", 1},
	}
	for _, tt := range tests {
		got, err := Compare(tt.a, tt.b)
		if err != nil {
			t.Errorf("Compare(%q, %q): %v", tt.a, tt.b, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestCompareRejectsInvalidVersions(t *testing.T) {
	for _, value := range []string{"", "dev", "dev (abc1234)", "0.0", "0.0.1.2", "a.b.c", "-1.0.0"} {
		if _, err := Compare(value, "0.0.1"); err == nil {
			t.Errorf("Compare(%q, 0.0.1) should fail", value)
		}
	}
}

func withLatestURL(t *testing.T, server *httptest.Server) {
	t.Helper()
	previous := latestReleaseURL
	latestReleaseURL = server.URL
	t.Cleanup(func() { latestReleaseURL = previous })
}

func TestCheckReportsAvailableUpdate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("request should identify the client")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.0.2","html_url":"https://github.com/eliasLoker/lightlaunchpad/releases/tag/v0.0.2"}`))
	}))
	defer server.Close()
	withLatestURL(t, server)

	result, err := Check(context.Background(), "0.0.1")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !result.Available || result.Latest != "0.0.2" || !strings.Contains(result.URL, "v0.0.2") {
		t.Errorf("result = %+v", result)
	}
}

func TestCheckUpToDate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.0.2","html_url":"https://example.test"}`))
	}))
	defer server.Close()
	withLatestURL(t, server)

	result, err := Check(context.Background(), "0.0.2")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if result.Available {
		t.Errorf("result = %+v, want no update", result)
	}
}

func TestCheckFailsOnBadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer server.Close()
	withLatestURL(t, server)

	if _, err := Check(context.Background(), "0.0.1"); err == nil {
		t.Fatal("Check should fail on non-200 response")
	}
}

func TestCheckFailsOnInvalidTag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"nightly"}`))
	}))
	defer server.Close()
	withLatestURL(t, server)

	if _, err := Check(context.Background(), "0.0.1"); err == nil {
		t.Fatal("Check should fail on a non-semver tag")
	}
}
