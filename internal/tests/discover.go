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
)

type DiscoverOptions struct {
	Dir         string
	GradlewPath string
	Env         []string
}

type discoverMarker struct {
	Type    string   `json:"type"`
	Module  string   `json:"module"`
	Tasks   []string `json:"tasks"`
	Error   string   `json:"error"`
	Modules int      `json:"modules"`
}

type discoverModule struct {
	Module string
	Tasks  []string
	Error  string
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
					Module: marker.Module,
					Tasks:  append([]string(nil), marker.Tasks...),
					Error:  marker.Error,
				})
			case "done":
				p.done = true
			}
		}
		return
	}
	if len(p.lines) >= maxCapturedOutput {
		p.lines = p.lines[len(p.lines)-maxCapturedOutput+1:]
	}
	p.lines = append(p.lines, line)
}

func (p *discoveryParser) failureReason(exitCode int) string {
	return failureReasonFromLines(p.lines, exitCode, "Discovery failed")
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
		suites, err := suitesForModule(path, record.Tasks)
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

func suitesForModule(module string, tasks []string) ([]Suite, error) {
	seen := make(map[string]bool, len(tasks))
	suites := make([]Suite, 0, len(tasks))
	for _, raw := range tasks {
		task := strings.TrimSpace(raw)
		if task == "" {
			return nil, errors.New("test task name is empty")
		}
		if seen[task] {
			continue
		}
		seen[task] = true
		suite, err := NewSuite(SuiteKey{Module: module, Task: task})
		if err != nil {
			return nil, err
		}
		suites = append(suites, suite)
	}
	if len(suites) == 0 {
		return nil, errors.New("no test tasks")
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
