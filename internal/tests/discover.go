package tests

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/runner"
)

//go:embed discover.gradle
var discoverScript []byte

const (
	discoverMarkerPrefix = "@@LIGHLLAUNCHPAD_TESTS@@"
	maxDiscoveryOutput   = 1000
)

type DiscoverOptions struct {
	Dir         string
	GradlewPath string
	Env         []string
}

type discoverMarker struct {
	Type    string   `json:"type"`
	Module  string   `json:"module"`
	Task    string   `json:"task"`
	Sources []string `json:"sources"`
	Error   string   `json:"error"`
	Modules int      `json:"modules"`
}

type discoverModule struct {
	Module  string
	Task    string
	Sources []string
	Error   string
}

type discoveryParser struct {
	modules []discoverModule
	lines   []string
	done    bool
}

func newDiscoveryParser() *discoveryParser {
	return &discoveryParser{}
}

func (p *discoveryParser) addLine(line string) {
	if raw, ok := discoveryMarkerPayload(line); ok {
		var marker discoverMarker
		if json.Unmarshal(raw, &marker) == nil {
			switch marker.Type {
			case "module":
				p.modules = append(p.modules, discoverModule{
					Module:  marker.Module,
					Task:    marker.Task,
					Sources: append([]string(nil), marker.Sources...),
					Error:   marker.Error,
				})
			case "done":
				p.done = true
			}
		}
		return
	}
	if len(p.lines) >= maxDiscoveryOutput {
		p.lines = p.lines[len(p.lines)-maxDiscoveryOutput+1:]
	}
	p.lines = append(p.lines, line)
}

func (p *discoveryParser) failureReason(exitCode int) string {
	for i, line := range p.lines {
		if !strings.Contains(line, "What went wrong") {
			continue
		}
		for j := i + 1; j < len(p.lines); j++ {
			trimmed := strings.TrimSpace(p.lines[j])
			if trimmed == "" {
				continue
			}
			if strings.HasPrefix(trimmed, "*") {
				break
			}
			return trimmed
		}
	}
	if exitCode != 0 {
		return fmt.Sprintf("Exit code %d", exitCode)
	}
	return "Discovery failed"
}

func (p *discoveryParser) discovery() (Discovery, error) {
	modules := make([]Module, 0, len(p.modules))
	for _, record := range p.modules {
		path := strings.TrimSpace(record.Module)
		if path == "" {
			return Discovery{}, errors.New("discover tests: module path is empty")
		}
		if reason := strings.TrimSpace(record.Error); reason != "" {
			modules = append(modules, Module{Path: path, Error: reason})
			continue
		}
		task := strings.TrimSpace(record.Task)
		if task == "" {
			return Discovery{}, fmt.Errorf("discover tests: module %s has no test task", path)
		}
		classes, err := scanTestSources(record.Sources)
		if err != nil {
			modules = append(modules, Module{Path: path, Error: err.Error()})
			continue
		}
		suites, err := suitesForModule(path, task, classes)
		if err != nil {
			return Discovery{}, fmt.Errorf("discover tests: module %s: %w", path, err)
		}
		modules = append(modules, Module{Path: path, Suites: suites})
	}
	discovery, err := NewDiscovery(modules)
	if err != nil {
		return Discovery{}, err
	}
	return discovery, nil
}

func discoveryMarkerPayload(line string) ([]byte, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, discoverMarkerPrefix) {
		return nil, false
	}
	return []byte(strings.TrimSpace(strings.TrimPrefix(trimmed, discoverMarkerPrefix))), true
}

func suitesForModule(module, task string, classes []string) ([]Suite, error) {
	grouped := make(map[Type][]string)
	for _, className := range classes {
		testType, ok := Classify(className)
		if !ok {
			continue
		}
		grouped[testType] = append(grouped[testType], className)
	}
	var suites []Suite
	for _, testType := range Types() {
		if len(grouped[testType]) == 0 {
			continue
		}
		suite, err := NewSuite(SuiteKey{Module: module, Task: task, Type: testType}, grouped[testType])
		if err != nil {
			return nil, err
		}
		suites = append(suites, suite)
	}
	return suites, nil
}

func Discover(options DiscoverOptions) (Discovery, error) {
	if options.Dir == "" {
		return Discovery{}, errors.New("discover tests: project directory is empty")
	}
	if options.GradlewPath == "" {
		return Discovery{}, errors.New("discover tests: gradlew path is empty")
	}

	tempDir, err := os.MkdirTemp("", "lightlaunchpad-tests-*")
	if err != nil {
		return Discovery{}, fmt.Errorf("discover tests: create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	scriptPath := filepath.Join(tempDir, "discover.gradle")
	if err := os.WriteFile(scriptPath, discoverScript, 0o600); err != nil {
		return Discovery{}, fmt.Errorf("discover tests: write init script: %w", err)
	}

	commandPath, commandArgs := android.GradleCommand(options.GradlewPath, discoverArgs(scriptPath))
	session, err := runner.Start(runner.Spec{
		Name: "Test discovery",
		Path: commandPath,
		Args: commandArgs,
		Dir:  options.Dir,
		Env:  options.Env,
	})
	if err != nil {
		return Discovery{}, err
	}

	parser := newDiscoveryParser()
	var exited runner.Result
	for event := range session.Events() {
		switch event.Kind {
		case runner.KindLine:
			parser.addLine(event.Line)
		case runner.KindExited:
			exited = event.Result
		}
	}
	switch {
	case exited.Canceled:
		return Discovery{}, errors.New("discover tests: cancelled")
	case exited.Err != nil:
		return Discovery{}, fmt.Errorf("discover tests: %w", exited.Err)
	case exited.ExitCode != 0:
		return Discovery{}, fmt.Errorf("discover tests: %s", parser.failureReason(exited.ExitCode))
	case !parser.done:
		return Discovery{}, errors.New("discover tests: ended without a result")
	}
	return parser.discovery()
}

func discoverArgs(scriptPath string) []string {
	return []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", scriptPath,
		"llpDiscoverTests",
	}
}
