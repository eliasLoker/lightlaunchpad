package tests

import (
	"reflect"
	"strings"
	"testing"
)

func TestPlanSuiteCopiesSuite(t *testing.T) {
	original := suite(t, ":data", "jvmTest", TypeIntegration, "com.example.SecondIntegrationTest", "com.example.FirstIntegrationTest")
	plan := PlanSuite(original)
	if plan.Type != TypeIntegration || len(plan.Suites) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	plan.Suites[0].Classes[0] = "changed"
	if got := original.Classes[0]; got != "com.example.FirstIntegrationTest" {
		t.Fatalf("original class changed through plan: %q", got)
	}
}

func TestPlanTypeKeepsModuleOrderAndFiltersType(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":first", Suites: []Suite{
			suite(t, ":first", "jvmTest", TypeUnit, "first.FirstTest"),
			suite(t, ":first", "jvmTest", TypeIntegration, "first.FirstIntegrationTest"),
		}},
		{Path: ":broken", Error: "inspect failed"},
		{Path: ":second", Suites: []Suite{
			suite(t, ":second", "jvmTest", TypeIntegration, "second.SecondIntegrationTest"),
			suite(t, ":second", "jvmTest", TypeViewModel, "second.ViewViewModelTest"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	plan := PlanType(discovery, TypeIntegration)
	if plan.Type != TypeIntegration || len(plan.Suites) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Suites[0].Key.Module != ":first" || plan.Suites[1].Key.Module != ":second" {
		t.Fatalf("suite order = %+v", plan.Suites)
	}
	for _, value := range plan.Suites {
		if value.Key.Type != TypeIntegration {
			t.Fatalf("suite of another type in plan: %+v", value)
		}
	}
}

func TestPlanTypeEmptyForMissingType(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":data", Suites: []Suite{suite(t, ":data", "jvmTest", TypeIntegration, "data.DataIntegrationTest")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanType(discovery, TypeViewModel)
	if !plan.Empty() {
		t.Fatalf("plan = %+v, want empty", plan)
	}
}

func TestTaskPath(t *testing.T) {
	cases := map[SuiteKey]string{
		suiteKey(":data", "jvmTest", TypeIntegration):            ":data:jvmTest",
		suiteKey(":feature:data", "testDebugUnitTest", TypeUnit): ":feature:data:testDebugUnitTest",
		suiteKey(":", "test", TypeUnit):                          ":test",
	}
	for key, want := range cases {
		if got := key.TaskPath(); got != want {
			t.Errorf("%q TaskPath() = %q, want %q", key.Module, got, want)
		}
	}
}

func TestRunArgsFilterSuiteClasses(t *testing.T) {
	discovery, err := NewDiscovery([]Module{
		{Path: ":data", Suites: []Suite{
			suite(t, ":data", "jvmTest", TypeUnit, "data.MapperTest"),
			suite(t, ":data", "jvmTest", TypeIntegration, "data.DaoIntegrationTest", "data.DatabaseIntegrationTest"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanType(discovery, TypeIntegration)
	args := runArgs("/tmp/run.gradle", plan.Suites[0])
	want := []string{
		"--console=plain",
		"--no-configuration-cache",
		"--no-parallel",
		"--init-script", "/tmp/run.gradle",
		"-PllpTestTaskPath=:data:jvmTest",
		":data:jvmTest",
		"--tests", "data.DaoIntegrationTest",
		"--tests", "data.DatabaseIntegrationTest",
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("args = %q, want %q", args, want)
	}
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "MapperTest") {
		t.Fatalf("args contain a class of another type: %q", joined)
	}
}

func TestCommandLine(t *testing.T) {
	value := suite(t, ":data", "jvmTest", TypeIntegration, "data.DaoIntegrationTest")
	want := "./gradlew :data:jvmTest --tests data.DaoIntegrationTest --console=plain"
	if got := CommandLine(value); got != want {
		t.Fatalf("CommandLine() = %q, want %q", got, want)
	}
}
