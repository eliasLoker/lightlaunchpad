package tests

import (
	"fmt"
	"strings"
)

type Plan struct {
	Task   string
	Suites []Suite
}

func PlanSuite(suite Suite) Plan {
	return Plan{Task: suite.Key.Task, Suites: []Suite{suite.clone()}}
}

func PlanTask(discovery Discovery, task string) Plan {
	return PlanSuites(task, discovery.Suites())
}

func PlanSuites(task string, suites []Suite) Plan {
	plan := Plan{Task: task}
	for _, suite := range suites {
		if suite.Key.Task == task {
			plan.Suites = append(plan.Suites, suite.clone())
		}
	}
	return plan
}

func (p Plan) Empty() bool {
	return len(p.Suites) == 0
}

func normalizePlan(plan Plan) (Plan, error) {
	task := strings.TrimSpace(plan.Task)
	if task == "" {
		return Plan{}, fmt.Errorf("run plan: task is empty")
	}
	if len(plan.Suites) == 0 {
		return Plan{}, fmt.Errorf("run plan: no suites to run")
	}
	normalized := Plan{Task: task, Suites: make([]Suite, 0, len(plan.Suites))}
	for _, suite := range plan.Suites {
		if !suite.Key.Valid() {
			return Plan{}, fmt.Errorf("run plan: suite key %s:%s is invalid", suite.Key.Module, suite.Key.Task)
		}
		if suite.Key.Task != task {
			return Plan{}, fmt.Errorf("run plan: suite %s:%s does not belong to task %s", suite.Key.Module, suite.Key.Task, task)
		}
		value, err := NewSuite(suite.Key)
		if err != nil {
			return Plan{}, fmt.Errorf("run plan: %w", err)
		}
		normalized.Suites = append(normalized.Suites, value)
	}
	return normalized, nil
}

func runArgs(scriptPath string, suite Suite) []string {
	taskPath := suite.Key.TaskPath()
	return []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", scriptPath,
		"-PllpTestTaskPath=" + taskPath,
		taskPath,
	}
}

func CommandLine(suite Suite) string {
	return "./gradlew " + suite.Key.TaskPath() + " --console=plain"
}
