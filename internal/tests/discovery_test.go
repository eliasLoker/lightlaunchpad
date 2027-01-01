package tests

import (
	"testing"
)

func suiteKey(module, task string) SuiteKey {
	return SuiteKey{Module: module, Task: task}
}

func suite(t *testing.T, module, task string) Suite {
	t.Helper()
	value, err := NewSuite(suiteKey(module, task))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestNewDiscoveryOrdersModulesAndSuites(t *testing.T) {
	modules := []Module{
		{Path: ":data", Suites: []Suite{suite(t, ":data", "jvmTest")}},
		{Path: ":common-presentation", Suites: []Suite{suite(t, ":common-presentation", "jvmTest")}},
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
			{Path: ":data", Suites: []Suite{suite(t, ":other", "jvmTest")}},
		},
		"duplicate suite": {
			{Path: ":data", Suites: []Suite{
				suite(t, ":data", "jvmTest"),
				suite(t, ":data", "jvmTest"),
			}},
		},
		"invalid suite": {
			{Path: ":data", Suites: []Suite{{Key: suiteKey(":data", "")}}},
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
	original := suite(t, ":data", "jvmTest")
	discovery, err := NewDiscovery([]Module{{Path: ":data", Suites: []Suite{original}}})
	if err != nil {
		t.Fatal(err)
	}
	suites := discovery.Suites()
	suites[0].Key.Task = "changed"
	if got := discovery.Modules[0].Suites[0].Key.Task; got != "jvmTest" {
		t.Fatalf("suite task changed through returned suite: %q", got)
	}
}
