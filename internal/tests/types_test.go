package tests

import (
	"reflect"
	"testing"
)

func TestTypesOrder(t *testing.T) {
	want := []Type{TypeUnit, TypeIntegration, TypeViewModel}
	if got := Types(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Types() = %v, want %v", got, want)
	}
	types := Types()
	types[0] = "changed"
	if got := Types(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Types() shares its backing array: %v", got)
	}
}

func TestSuiteKeyString(t *testing.T) {
	key := SuiteKey{Module: ":data", Task: "jvmTest", Type: TypeIntegration}
	if got := key.String(); got != ":data:jvmTest:integration" {
		t.Fatalf("SuiteKey.String() = %q", got)
	}
}

func TestParseType(t *testing.T) {
	for _, testType := range Types() {
		got, ok := ParseType(string(testType))
		if !ok || got != testType {
			t.Errorf("ParseType(%q) = %q, %v; want %q, true", testType, got, ok, testType)
		}
	}
	if _, ok := ParseType("unknown"); ok {
		t.Error("ParseType(unknown) succeeded")
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		want Type
		ok   bool
	}{
		{name: "com.example.MainMapperTest", want: TypeUnit, ok: true},
		{name: "com.example.CommandsDaoOrderingIntegrationTest", want: TypeIntegration, ok: true},
		{name: "com.example.HomeViewModelTest", want: TypeViewModel, ok: true},
		{name: "HomeViewModelTest", want: TypeViewModel, ok: true},
		{name: "IntegrationTest", want: TypeIntegration, ok: true},
		{name: "Test", want: TypeUnit, ok: true},
		{name: "com.example.TestHelper", ok: false},
		{name: "com.example.IntegrationHelper", ok: false},
		{name: "", ok: false},
	}
	for _, tc := range cases {
		got, ok := Classify(tc.name)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Classify(%q) = %q, %v; want %q, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
