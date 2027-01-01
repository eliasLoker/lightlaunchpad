package tests

import (
	"reflect"
	"testing"
)

func suiteKey(module, task string, testType Type) SuiteKey {
	return SuiteKey{Module: module, Task: task, Type: testType}
}

func suite(t *testing.T, module, task string, testType Type, classes ...string) Suite {
	t.Helper()
	value, err := NewSuite(suiteKey(module, task, testType), classes)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestNewSuiteNormalizesClasses(t *testing.T) {
	got, err := NewSuite(
		suiteKey(":data", "jvmTest", TypeIntegration),
		[]string{" com.example.SecondIntegrationTest ", "com.example.FirstIntegrationTest", "", "com.example.SecondIntegrationTest"},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"com.example.FirstIntegrationTest", "com.example.SecondIntegrationTest"}
	if !reflect.DeepEqual(got.Classes, want) {
		t.Fatalf("classes = %v, want %v", got.Classes, want)
	}
}

func TestNewSuiteRejectsInvalidKeyAndEmptyClasses(t *testing.T) {
	valid := suiteKey(":data", "jvmTest", TypeIntegration)
	if _, err := NewSuite(SuiteKey{}, []string{"ExampleTest"}); err == nil {
		t.Error("invalid key was accepted")
	}
	if _, err := NewSuite(valid, []string{" ", ""}); err == nil {
		t.Error("suite without test classes was accepted")
	}
}

func TestNewDiscoveryOrdersModulesAndSuites(t *testing.T) {
	modules := []Module{
		{Path: ":data", Suites: []Suite{suite(t, ":data", "jvmTest", TypeIntegration, "data.CommandsDaoIntegrationTest")}},
		{Path: ":common-presentation", Suites: []Suite{suite(t, ":common-presentation", "jvmTest", TypeUnit, "presentation.MainMapperTest")}},
	}
	got, err := NewDiscovery(modules)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Modules) != 2 || got.Modules[0].Path != ":data" || got.Modules[1].Path != ":common-presentation" {
		t.Fatalf("modules = %+v", got.Modules)
	}
	suites := got.Suites()
	if len(suites) != 2 || suites[0].Key.Module != ":data" || suites[1].Key.Module != ":common-presentation" {
		t.Fatalf("suites = %+v", suites)
	}
}

func TestNewDiscoveryOmitsModulesWithoutTests(t *testing.T) {
	got, err := NewDiscovery([]Module{
		{Path: ":empty"},
		{Path: ":data", Error: "failed to inspect tests"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Modules) != 1 || got.Modules[0].Path != ":data" || got.Modules[0].Error != "failed to inspect tests" {
		t.Fatalf("modules = %+v", got.Modules)
	}
}

func TestNewDiscoveryRejectsInvalidRecords(t *testing.T) {
	cases := map[string][]Module{
		"empty module": {
			{Path: " "},
		},
		"duplicate module": {
			{Path: ":data"},
			{Path: ":data"},
		},
		"suite from another module": {
			{Path: ":data", Suites: []Suite{suite(t, ":other", "jvmTest", TypeUnit, "ExampleTest")}},
		},
		"duplicate suite": {
			{Path: ":data", Suites: []Suite{
				suite(t, ":data", "jvmTest", TypeIntegration, "FirstIntegrationTest"),
				suite(t, ":data", "jvmTest", TypeIntegration, "SecondIntegrationTest"),
			}},
		},
		"invalid suite": {
			{Path: ":data", Suites: []Suite{{Key: suiteKey(":data", "jvmTest", TypeUnit)}}},
		},
	}
	for name, modules := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := NewDiscovery(modules); err == nil {
				t.Fatal("invalid discovery was accepted")
			}
		})
	}
}

func TestDiscoverySuitesReturnsACopy(t *testing.T) {
	original := suite(t, ":data", "jvmTest", TypeIntegration, "CommandsDaoIntegrationTest")
	discovery, err := NewDiscovery([]Module{{Path: ":data", Suites: []Suite{original}}})
	if err != nil {
		t.Fatal(err)
	}
	suites := discovery.Suites()
	suites[0].Classes[0] = "changed"
	if got := discovery.Modules[0].Suites[0].Classes[0]; got != "CommandsDaoIntegrationTest" {
		t.Fatalf("class name changed through returned suite: %q", got)
	}
}
