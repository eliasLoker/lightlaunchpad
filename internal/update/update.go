package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	Repository = "eliasLoker/lightlaunchpad"
)

const (
	unixInstallCommand    = "curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh"
	windowsInstallCommand = `powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"`
)

func InstallCommand(goos string) string {
	if goos == "windows" {
		return windowsInstallCommand
	}
	return unixInstallCommand
}

var latestReleaseURL = "https://api.github.com/repos/" + Repository + "/releases/latest"

const (
	requestTimeout = 5 * time.Second
	maxBodyBytes   = 64 << 10
)

type Result struct {
	Latest    string
	URL       string
	Available bool
}

func Check(ctx context.Context, current string) (Result, error) {
	if _, err := parse(current); err != nil {
		return Result{}, fmt.Errorf("current version %q: %w", current, err)
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return Result{}, fmt.Errorf("check latest release: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "lightlaunchpad")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("check latest release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("check latest release: unexpected status %s", resp.Status)
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes)).Decode(&payload); err != nil {
		return Result{}, fmt.Errorf("check latest release: decode response: %w", err)
	}
	tag := strings.TrimSpace(payload.TagName)
	latest := strings.TrimPrefix(tag, "v")
	if latest == "" {
		return Result{}, fmt.Errorf("check latest release: missing tag_name")
	}
	if _, err := parse(latest); err != nil {
		return Result{}, fmt.Errorf("latest release tag %q: %w", tag, err)
	}
	older, err := Compare(current, latest)
	if err != nil {
		return Result{}, err
	}
	return Result{Latest: latest, URL: payload.HTMLURL, Available: older < 0}, nil
}

func Compare(a, b string) (int, error) {
	left, err := parse(a)
	if err != nil {
		return 0, fmt.Errorf("version %q: %w", a, err)
	}
	right, err := parse(b)
	if err != nil {
		return 0, fmt.Errorf("version %q: %w", b, err)
	}
	for i := range left {
		if left[i] < right[i] {
			return -1, nil
		}
		if left[i] > right[i] {
			return 1, nil
		}
	}
	return 0, nil
}

func parse(value string) ([3]int, error) {
	var parsed [3]int
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if i := strings.IndexAny(value, "-+"); i >= 0 {
		value = value[:i]
	}
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return parsed, fmt.Errorf("want MAJOR.MINOR.PATCH")
	}
	for i, part := range parts {
		if part == "" {
			return parsed, fmt.Errorf("want MAJOR.MINOR.PATCH")
		}
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return parsed, fmt.Errorf("invalid numeric part %q", part)
		}
		parsed[i] = number
	}
	return parsed, nil
}
