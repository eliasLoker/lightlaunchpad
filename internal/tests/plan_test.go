package tests

import (
	"reflect"
	"testing"
)

func TestPlanSuiteCopiesSuite(t *testing.T) {
	original := suite(t, ":data", "jvmTest")
	plan := PlanSuite(original)
	if plan.Task != "jvmTest" || len(plan.Suites) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	plan.Suites[0].Key.Task = "changed"
	if got := original.Key.Task; got != "jvmTest" {
		t.Fatalf("original task changed through plan: %q", got)
	}
}

func TestPlanTaskKeepsModuleOrderAndFiltersTask(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":first", Suites: []Suite{
			suite(t, ":first", "test"),
			suite(t, ":first", "jvmTest"),
		}},
		{Path: ":broken", Error: "inspect failed"},
		{Path: ":second", Suites: []Suite{
			suite(t, ":second", "jvmTest"),
			suite(t, ":second", "integrationTest"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	plan := PlanTask(discovery, "jvmTest")
	if plan.Task != "jvmTest" || len(plan.Suites) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Suites[0].Key.Module != ":first" || plan.Suites[1].Key.Module != ":second" {
		t.Fatalf("suite order = %+v", plan.Suites)
	}
	for _, value := range plan.Suites {
		if value.Key.Task != "jvmTest" {
			t.Fatalf("suite of another task in plan: %+v", value)
		}
	}
}

func TestPlanSuitesKeepsGivenSuiteOrder(t *testing.T) {
	plan := PlanSuites("jvmTest", []Suite{
		suite(t, ":second", "jvmTest"),
		suite(t, ":first", "integrationTest"),
		suite(t, ":third", "jvmTest"),
	})
	if plan.Task != "jvmTest" || len(plan.Suites) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Suites[0].Key.Module != ":second" || plan.Suites[1].Key.Module != ":third" {
		t.Fatalf("suite order = %+v", plan.Suites)
	}
}

func TestPlanTaskEmptyForMissingTask(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":data", Suites: []Suite{suite(t, ":data", "jvmTest")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanTask(discovery, "integrationTest")
	if !plan.Empty() {
		t.Fatalf("plan = %+v, want empty", plan)
	}
}

func TestRunArgsDoNotFilterClasses(t *testing.T) {
	value := suite(t, ":data", "jvmTest")
	args := runArgs("/tmp/run.gradle", value)
	want := []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", "/tmp/run.gradle",
		"-PllpTestTaskPath=:data:jvmTest",
		":data:jvmTest",
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("args = %q, want %q", args, want)
	}
}

func TestCommandLine(t *testing.T) {
	value := suite(t, ":data", "jvmTest")
	want := "./gradlew :data:jvmTest --console=plain"
	if got := CommandLine(value); got != want {
		t.Fatalf("CommandLine() = %q, want %q", got, want)
	}
}
