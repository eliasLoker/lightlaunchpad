package tests

import (
	"fmt"
	"sort"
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
				return Discovery{}, fmt.Errorf("discover tests: suite %s:%s:%s belongs to module %s", suite.Key.Module, suite.Key.Task, suite.Key.Type, path)
			}
			if seenSuites[suite.Key] {
				return Discovery{}, fmt.Errorf("discover tests: suite %s:%s:%s is listed more than once in module %s", suite.Key.Module, suite.Key.Task, suite.Key.Type, path)
			}
			normalized, err := NewSuite(suite.Key, suite.Classes)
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

func NewSuite(key SuiteKey, classes []string) (Suite, error) {
	if !key.Valid() {
		return Suite{}, fmt.Errorf("suite key %s:%s:%s is invalid", key.Module, key.Task, key.Type)
	}
	seen := make(map[string]bool, len(classes))
	normalized := make([]string, 0, len(classes))
	for _, className := range classes {
		name := strings.TrimSpace(className)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		normalized = append(normalized, name)
	}
	if len(normalized) == 0 {
		return Suite{}, fmt.Errorf("suite %s:%s:%s has no test classes", key.Module, key.Task, key.Type)
	}
	sort.Strings(normalized)
	return Suite{Key: key, Classes: normalized}, nil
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
