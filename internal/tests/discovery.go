package tests

import (
	"fmt"
	"strings"
)

type DiscoveryStatus string

const (
	DiscoveryNotStarted DiscoveryStatus = "not-started"
	DiscoveryRunning    DiscoveryStatus = "running"
	DiscoveryReady      DiscoveryStatus = "ready"
	DiscoveryFailed     DiscoveryStatus = "failed"
)

type Discovery struct {
	Modules []Module
}

type Module struct {
	Path   string
	Suites []Suite
	Error  string
}

func NewDiscovery(modules []Module) (Discovery, error) {
	discovery := Discovery{}
	seenModules := make(map[string]bool, len(modules))
	for _, module := range modules {
		path := strings.TrimSpace(module.Path)
		if path == "" {
			return Discovery{}, fmt.Errorf("discover tests: module path is empty")
		}
		if seenModules[path] {
			return Discovery{}, fmt.Errorf("discover tests: module %s is listed more than once", path)
		}
		seenModules[path] = true

		record := Module{Path: path, Error: strings.TrimSpace(module.Error)}
		seenSuites := make(map[SuiteKey]bool, len(module.Suites))
		for _, suite := range module.Suites {
			if suite.Key.Module != path {
				return Discovery{}, fmt.Errorf("discover tests: suite %s:%s belongs to module %s", suite.Key.Module, suite.Key.Task, path)
			}
			if seenSuites[suite.Key] {
				return Discovery{}, fmt.Errorf("discover tests: suite %s:%s is listed more than once in module %s", suite.Key.Module, suite.Key.Task, path)
			}
			normalized, err := NewSuite(suite.Key)
			if err != nil {
				return Discovery{}, fmt.Errorf("discover tests: module %s: %w", path, err)
			}
			seenSuites[normalized.Key] = true
			record.Suites = append(record.Suites, normalized)
		}
		if len(record.Suites) == 0 && record.Error == "" {
			continue
		}
		discovery.Modules = append(discovery.Modules, record)
	}
	return discovery, nil
}

func (d Discovery) Suites() []Suite {
	var suites []Suite
	for _, module := range d.Modules {
		for _, suite := range module.Suites {
			suites = append(suites, suite.clone())
		}
	}
	return suites
}

func (s Suite) clone() Suite {
	return Suite{Key: s.Key}
}
