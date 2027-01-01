package tests

import (
	"testing"
)

func TestSuiteKeyStringAndTaskPath(t *testing.T) {
	key := SuiteKey{Module: ":data", Task: "jvmTest"}
	if got := key.String(); got != ":data:jvmTest" {
		t.Fatalf("SuiteKey.String() = %q", got)
	}
	cases := map[SuiteKey]string{
		{Module: ":data", Task: "jvmTest"}:                   ":data:jvmTest",
		{Module: ":feature:data", Task: "testDebugUnitTest"}: ":feature:data:testDebugUnitTest",
		{Module: ":", Task: "test"}:                          ":test",
	}
	for key, want := range cases {
		if got := key.TaskPath(); got != want {
			t.Errorf("%q TaskPath() = %q, want %q", key.Module, got, want)
		}
	}
}

func TestNewSuiteRejectsInvalidKey(t *testing.T) {
	if _, err := NewSuite(SuiteKey{}); err == nil {
		t.Error("invalid key was accepted")
	}
	if _, err := NewSuite(SuiteKey{Module: ":data"}); err == nil {
		t.Error("suite without task was accepted")
	}
}
