package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func discoverPayload(t *testing.T, value map[string]any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return discoverMarkerPrefix + string(data)
}

func discoverShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func requireDiscoverPOSIXShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake Gradle wrapper requires a POSIX shell")
	}
}

func writeDiscoverGradlew(t *testing.T, lines []string, exitCode int) string {
	t.Helper()
	requireDiscoverPOSIXShell(t)
	var body strings.Builder
	body.WriteString("#!/bin/sh\n")
	for _, line := range lines {
		fmt.Fprintf(&body, "printf '%%s\\n' %s\n", discoverShellQuote(line))
	}
	fmt.Fprintf(&body, "exit %d\n", exitCode)
	path := filepath.Join(t.TempDir(), "gradlew")
	if err := os.WriteFile(path, []byte(body.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDiscoverArgs(t *testing.T) {
	args := discoverArgs("/tmp/discover.gradle")
	want := []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", "/tmp/discover.gradle",
		"llpDiscoverTests",
	}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Fatalf("args = %q, want %q", args, want)
	}
}

func TestEmbeddedDiscoverScriptMatchesProtocol(t *testing.T) {
	script := string(discoverScript)
	for _, want := range []string{
		discoverMarkerPrefix,
		`"llpDiscoverTests"`,
		"org.gradle.api.tasks.testing.Test",
		`"jvmTest"`,
		`"testDebugUnitTest"`,
		"commonTest",
		"sourceSets",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("discover script is missing %q", want)
		}
	}
}

func TestDiscoverRejectsEmptyOptions(t *testing.T) {
	if _, err := Discover(DiscoverOptions{GradlewPath: "/bin/true"}); err == nil {
		t.Error("expected error for empty project directory")
	}
	if _, err := Discover(DiscoverOptions{Dir: t.TempDir()}); err == nil {
		t.Error("expected error for empty gradlew path")
	}
}

func TestDiscoverReadsModulesAndClassifiesClasses(t *testing.T) {
	dir := t.TempDir()
	dataSources := filepath.Join(dir, "data", "src", "commonTest", "kotlin")
	presentationSources := filepath.Join(dir, "common-presentation", "src", "commonTest", "kotlin")
	emptySources := filepath.Join(dir, "empty", "src", "test", "kotlin")
	writeSource(t, filepath.Join(dataSources, "com", "example", "CommandsDaoOrderingIntegrationTest.kt"), "package com.example\n\nclass CommandsDaoOrderingIntegrationTest\n")
	writeSource(t, filepath.Join(dataSources, "com", "example", "TestDatabase.kt"), "package com.example\n\nclass TestDatabase\n")
	writeSource(t, filepath.Join(presentationSources, "com", "example", "MainMapperTest.kt"), "package com.example\n\nclass MainMapperTest\n")
	writeSource(t, filepath.Join(presentationSources, "com", "example", "HomeViewModelTest.kt"), "package com.example\n\nclass HomeViewModelTest\n")
	writeSource(t, filepath.Join(emptySources, "com", "example", "TestHelper.kt"), "package com.example\n\nclass TestHelper\n")

	lines := []string{
		"> Task :llpDiscoverTests",
		discoverPayload(t, map[string]any{
			"type":    "module",
			"module":  ":common-presentation",
			"task":    "jvmTest",
			"sources": []string{presentationSources},
		}),
		discoverMarkerPrefix + "not-json",
		discoverPayload(t, map[string]any{"type": "unknown"}),
		discoverPayload(t, map[string]any{
			"type":    "module",
			"module":  ":data",
			"task":    "jvmTest",
			"sources": []string{dataSources},
		}),
		discoverPayload(t, map[string]any{
			"type":    "module",
			"module":  ":empty",
			"task":    "test",
			"sources": []string{emptySources, filepath.Join(dir, "missing")},
		}),
		discoverPayload(t, map[string]any{"type": "done", "modules": 3}),
		"BUILD SUCCESSFUL",
	}
	path := writeDiscoverGradlew(t, lines, 0)

	discovery, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Modules) != 2 {
		t.Fatalf("modules = %+v", discovery.Modules)
	}
	if discovery.Modules[0].Path != ":common-presentation" || discovery.Modules[1].Path != ":data" {
		t.Fatalf("module order = %+v", discovery.Modules)
	}
	presentation := discovery.Modules[0]
	if presentation.Error != "" || len(presentation.Suites) != 2 {
		t.Fatalf("presentation = %+v", presentation)
	}
	if presentation.Suites[0].Key != (SuiteKey{Module: ":common-presentation", Task: "jvmTest", Type: TypeUnit}) {
		t.Errorf("first presentation suite = %+v", presentation.Suites[0])
	}
	if presentation.Suites[1].Key.Type != TypeViewModel {
		t.Errorf("second presentation suite = %+v", presentation.Suites[1])
	}
	data := discovery.Modules[1]
	if data.Error != "" || len(data.Suites) != 1 {
		t.Fatalf("data = %+v", data)
	}
	suite := data.Suites[0]
	if suite.Key != (SuiteKey{Module: ":data", Task: "jvmTest", Type: TypeIntegration}) {
		t.Errorf("data suite key = %+v", suite.Key)
	}
	if len(suite.Classes) != 1 || suite.Classes[0] != "com.example.CommandsDaoOrderingIntegrationTest" {
		t.Errorf("data classes = %v", suite.Classes)
	}
}

func TestDiscoverReturnsEmptyResultWithoutTests(t *testing.T) {
	dir := t.TempDir()
	path := writeDiscoverGradlew(t, []string{
		discoverPayload(t, map[string]any{"type": "done", "modules": 0}),
	}, 0)

	discovery, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Modules) != 0 {
		t.Fatalf("modules = %+v", discovery.Modules)
	}
}

func TestDiscoverOmitsModulesWithoutTestClasses(t *testing.T) {
	dir := t.TempDir()
	sources := filepath.Join(dir, "lib", "src", "test", "kotlin")
	writeSource(t, filepath.Join(sources, "com", "example", "TestDatabase.kt"), "package com.example\n\nclass TestDatabase\n")
	path := writeDiscoverGradlew(t, []string{
		discoverPayload(t, map[string]any{
			"type":    "module",
			"module":  ":lib",
			"task":    "test",
			"sources": []string{sources},
		}),
		discoverPayload(t, map[string]any{"type": "done", "modules": 1}),
	}, 0)

	discovery, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Modules) != 0 {
		t.Fatalf("modules = %+v", discovery.Modules)
	}
}

func TestDiscoverKeepsPerModuleErrors(t *testing.T) {
	dir := t.TempDir()
	sources := filepath.Join(dir, "data", "src", "commonTest", "kotlin")
	writeSource(t, filepath.Join(sources, "com", "example", "CommandsDaoOrderingIntegrationTest.kt"), "package com.example\n\nclass CommandsDaoOrderingIntegrationTest\n")
	path := writeDiscoverGradlew(t, []string{
		discoverPayload(t, map[string]any{
			"type":   "module",
			"module": ":broken",
			"error":  "failed to inspect source sets",
		}),
		discoverPayload(t, map[string]any{
			"type":    "module",
			"module":  ":data",
			"task":    "jvmTest",
			"sources": []string{sources},
		}),
		discoverPayload(t, map[string]any{"type": "done", "modules": 2}),
	}, 0)

	discovery, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(discovery.Modules) != 2 {
		t.Fatalf("modules = %+v", discovery.Modules)
	}
	if discovery.Modules[0].Path != ":broken" || discovery.Modules[0].Error != "failed to inspect source sets" || len(discovery.Modules[0].Suites) != 0 {
		t.Fatalf("broken module = %+v", discovery.Modules[0])
	}
	if discovery.Modules[1].Path != ":data" || discovery.Modules[1].Error != "" || len(discovery.Modules[1].Suites) != 1 {
		t.Fatalf("data module = %+v", discovery.Modules[1])
	}
}

func TestDiscoverReportsGradleFailure(t *testing.T) {
	dir := t.TempDir()
	path := writeDiscoverGradlew(t, []string{
		"FAILURE: Build failed with an exception.",
		"* What went wrong:",
		"Could not configure project :data",
		"* Try:",
	}, 1)

	_, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path})
	if err == nil {
		t.Fatal("expected discovery error")
	}
	if !strings.Contains(err.Error(), "Could not configure project :data") {
		t.Fatalf("error = %q", err)
	}
}

func TestDiscoverRequiresDoneMarker(t *testing.T) {
	path := writeDiscoverGradlew(t, []string{"BUILD SUCCESSFUL"}, 0)
	if _, err := Discover(DiscoverOptions{Dir: t.TempDir(), GradlewPath: path}); err == nil {
		t.Fatal("expected error without done marker")
	}
}

func TestDiscoverRejectsInvalidModuleMarker(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name  string
		lines []string
	}{
		{
			name: "empty module",
			lines: []string{
				discoverPayload(t, map[string]any{"type": "module", "module": " ", "task": "jvmTest"}),
				discoverPayload(t, map[string]any{"type": "done"}),
			},
		},
		{
			name: "missing task",
			lines: []string{
				discoverPayload(t, map[string]any{"type": "module", "module": ":data"}),
				discoverPayload(t, map[string]any{"type": "done"}),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeDiscoverGradlew(t, tc.lines, 0)
			if _, err := Discover(DiscoverOptions{Dir: dir, GradlewPath: path}); err == nil {
				t.Fatal("expected invalid marker error")
			}
		})
	}
}
