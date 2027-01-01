package tests

import (
	"fmt"
	"strings"
)

type Plan struct {
	Type   Type
	Suites []Suite
}

func PlanSuite(suite Suite) Plan {
	return Plan{Type: suite.Key.Type, Suites: []Suite{suite.clone()}}
}

func PlanType(discovery Discovery, testType Type) Plan {
	plan := Plan{Type: testType}
	for _, module := range discovery.Modules {
		for _, suite := range module.Suites {
			if suite.Key.Type == testType {
				plan.Suites = append(plan.Suites, suite.clone())
			}
		}
	}
	return plan
}

func (p Plan) Empty() bool {
	return len(p.Suites) == 0
}

func normalizePlan(plan Plan) (Plan, error) {
	if !plan.Type.Valid() {
		return Plan{}, fmt.Errorf("run plan: test type %q is invalid", plan.Type)
	}
	if len(plan.Suites) == 0 {
		return Plan{}, fmt.Errorf("run plan: no suites to run")
	}
	normalized := Plan{Type: plan.Type, Suites: make([]Suite, 0, len(plan.Suites))}
	for _, suite := range plan.Suites {
		if !suite.Key.Valid() {
			return Plan{}, fmt.Errorf("run plan: suite key %s:%s:%s is invalid", suite.Key.Module, suite.Key.Task, suite.Key.Type)
		}
		if suite.Key.Type != plan.Type {
			return Plan{}, fmt.Errorf("run plan: suite %s:%s:%s does not match type %s", suite.Key.Module, suite.Key.Task, suite.Key.Type, plan.Type)
		}
		value, err := NewSuite(suite.Key, suite.Classes)
		if err != nil {
			return Plan{}, fmt.Errorf("run plan: %w", err)
		}
		normalized.Suites = append(normalized.Suites, value)
	}
	return normalized, nil
}

func runArgs(scriptPath string, suite Suite) []string {
	args := []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", scriptPath,
		"-PllpTestTaskPath=" + suite.Key.TaskPath(),
		suite.Key.TaskPath(),
	}
	for _, className := range suite.Classes {
		args = append(args, "--tests", className)
	}
	return args
}

func CommandLine(suite Suite) string {
	parts := []string{"./gradlew", suite.Key.TaskPath()}
	for _, className := range suite.Classes {
		parts = append(parts, "--tests", className)
	}
	parts = append(parts, "--console=plain")
	return strings.Join(parts, " ")
}
