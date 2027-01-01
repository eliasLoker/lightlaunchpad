package tests

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDeclaredClassesReadsTopLevelDeclarations(t *testing.T) {
	source := []byte(`package com.example.data

import com.other.Helper

// class CommentedOutTest
/* class BlockTest { } */
val label = "class StringTest"

class FirstIntegrationTest {
    class NestedTest
    val text = """
        class RawStringTest
    """
}

object SecondViewModelTest
`)
	got := declaredClasses(source)
	want := []string{
		"com.example.data.FirstIntegrationTest",
		"com.example.data.SecondViewModelTest",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("declaredClasses = %v, want %v", got, want)
	}
}

func TestDeclaredClassesReadsJavaAndWithoutPackage(t *testing.T) {
	java := []byte(`package com.example;

public final class ExampleTest {
    private static final String NAME = "class FakeTest";

    static class InnerTest {
    }
}
`)
	if got := declaredClasses(java); !reflect.DeepEqual(got, []string{"com.example.ExampleTest"}) {
		t.Fatalf("java declaredClasses = %v", got)
	}
	kotlin := []byte(`class RootTest
`)
	if got := declaredClasses(kotlin); !reflect.DeepEqual(got, []string{"RootTest"}) {
		t.Fatalf("root declaredClasses = %v", got)
	}
}

func TestDeclaredClassesDeduplicatesClassesInFile(t *testing.T) {
	source := []byte(`package com.example

class FirstTest
class FirstTest
`)
	got := declaredClasses(source)
	if !reflect.DeepEqual(got, []string{"com.example.FirstTest"}) {
		t.Fatalf("declaredClasses = %v", got)
	}
}

func TestScanTestSourcesWalksKotlinAndJavaFiles(t *testing.T) {
	root := t.TempDir()
	writeSource(t, filepath.Join(root, "com", "example", "FirstIntegrationTest.kt"), "package com.example\n\nclass FirstIntegrationTest\n")
	writeSource(t, filepath.Join(root, "com", "example", "MainMapperTest.java"), "package com.example;\n\npublic class MainMapperTest {}\n")
	writeSource(t, filepath.Join(root, "com", "example", "TestDatabase.kt"), "package com.example\n\nclass TestDatabase\n")
	writeSource(t, filepath.Join(root, "com", "example", "notes.txt"), "class IgnoredTest\n")
	writeSource(t, filepath.Join(root, ".hidden", "HiddenTest.kt"), "package com.example\n\nclass HiddenTest\n")
	other := t.TempDir()
	writeSource(t, filepath.Join(other, "com", "example", "FirstIntegrationTest.kt"), "package com.example\n\nclass FirstIntegrationTest\n")

	got, err := scanTestSources([]string{root, root, other, filepath.Join(root, "missing"), filepath.Join(root, "com", "example", "notes.txt")})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"com.example.FirstIntegrationTest",
		"com.example.MainMapperTest",
		"com.example.TestDatabase",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("scanTestSources = %v, want %v", got, want)
	}
}

func TestScanTestSourcesReturnsEmptyForMissingRoots(t *testing.T) {
	got, err := scanTestSources([]string{filepath.Join(t.TempDir(), "missing"), " "})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("scanTestSources = %v, want empty", got)
	}
}

func TestSuitesForModuleGroupsClassesByType(t *testing.T) {
	suites, err := suitesForModule(":data", "jvmTest", []string{
		"z.CommandsDaoOrderingIntegrationTest",
		"z.HomeViewModelTest",
		"z.Helper",
		"z.MainMapperTest",
		"z.SecondIntegrationTest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(suites) != 3 {
		t.Fatalf("suites = %+v", suites)
	}
	if suites[0].Key.Type != TypeUnit || suites[1].Key.Type != TypeIntegration || suites[2].Key.Type != TypeViewModel {
		t.Fatalf("suite order = %+v", suites)
	}
	if !reflect.DeepEqual(suites[0].Classes, []string{"z.MainMapperTest"}) {
		t.Errorf("unit classes = %v", suites[0].Classes)
	}
	if !reflect.DeepEqual(suites[1].Classes, []string{"z.CommandsDaoOrderingIntegrationTest", "z.SecondIntegrationTest"}) {
		t.Errorf("integration classes = %v", suites[1].Classes)
	}
	if !reflect.DeepEqual(suites[2].Classes, []string{"z.HomeViewModelTest"}) {
		t.Errorf("viewmodel classes = %v", suites[2].Classes)
	}
}

func writeSource(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
