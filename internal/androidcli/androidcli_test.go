package androidcli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectMissing(t *testing.T) {
	report := Detect(Env{
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
		GOOS:     "darwin",
		GOARCH:   "arm64",
	})
	if report.Status != StatusMissing {
		t.Fatalf("status = %q, want %q", report.Status, StatusMissing)
	}
	if report.Path != "" {
		t.Fatalf("path = %q, want empty", report.Path)
	}
	if report.OS != "darwin" || report.Arch != "arm64" {
		t.Fatalf("os/arch = %q/%q, want darwin/arm64", report.OS, report.Arch)
	}
}

func TestDetectFound(t *testing.T) {
	report := Detect(Env{
		LookPath: func(name string) (string, error) {
			if name != "android" {
				t.Fatalf("looked up %q, want android", name)
			}
			return "/usr/local/bin/android", nil
		},
		Run: func(path string, args ...string) (string, error) {
			if path != "/usr/local/bin/android" {
				t.Fatalf("ran %q", path)
			}
			if !strings.Contains(strings.Join(args, " "), "--version") {
				t.Fatalf("args = %v, want --version", args)
			}
			return "1.1.17205650\n", nil
		},
		GOOS:   "linux",
		GOARCH: "amd64",
	})
	if report.Status != StatusFound {
		t.Fatalf("status = %q, want %q", report.Status, StatusFound)
	}
	if report.Path != "/usr/local/bin/android" {
		t.Fatalf("path = %q", report.Path)
	}
	if report.Version != "1.1.17205650" {
		t.Fatalf("version = %q", report.Version)
	}
}

func TestDetectUnsupportedVersion(t *testing.T) {
	report := Detect(Env{
		LookPath: func(string) (string, error) { return "/usr/local/bin/android", nil },
		Run:      func(string, ...string) (string, error) { return "0.9.1\n", nil },
	})
	if report.Status != StatusUnsupported {
		t.Fatalf("status = %q, want %q", report.Status, StatusUnsupported)
	}
	if report.Version != "0.9.1" {
		t.Fatalf("version = %q", report.Version)
	}
}

func TestDetectUnreadableVersion(t *testing.T) {
	report := Detect(Env{
		LookPath: func(string) (string, error) { return "/usr/local/bin/android", nil },
		Run:      func(string, ...string) (string, error) { return "", errors.New("exec failed") },
	})
	if report.Status != StatusUnsupported {
		t.Fatalf("status = %q, want %q", report.Status, StatusUnsupported)
	}
}

func TestDetectEmptyLookPath(t *testing.T) {
	report := Detect(Env{LookPath: func(string) (string, error) { return "", nil }})
	if report.Status != StatusMissing {
		t.Fatalf("status = %q, want %q", report.Status, StatusMissing)
	}
}

func TestSupportedVersion(t *testing.T) {
	cases := map[string]bool{
		"1.1.17205650": true,
		"1.2.1":        true,
		"2.0.0":        true,
		"1.0.9":        false,
		"0.9.1":        false,
		"":             false,
		"dev":          false,
	}
	for version, want := range cases {
		if got := SupportedVersion(version); got != want {
			t.Errorf("SupportedVersion(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestParseVersionSkipsBanner(t *testing.T) {
	out := "\nTerms of Service\n1.1.17205650\n"
	if got := ParseVersion(out); got != "1.1.17205650" {
		t.Fatalf("ParseVersion = %q", got)
	}
}

func TestInstallHintPerOS(t *testing.T) {
	cases := []struct {
		goos   string
		goarch string
		want   string
	}{
		{"darwin", "arm64", "darwin_arm64"},
		{"darwin", "amd64", "darwin_x86_64"},
		{"linux", "arm64", "linux_arm64"},
		{"linux", "amd64", "linux_x86_64"},
		{"windows", "amd64", "windows_x86_64"},
		{"plan9", "amd64", DocsURL},
	}
	for _, tc := range cases {
		if got := InstallHint(tc.goos, tc.goarch); !strings.Contains(got, tc.want) {
			t.Errorf("InstallHint(%s, %s) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

func TestParseListOutput(t *testing.T) {
	output := []byte(`Downloading pack...
{
  "success": true,
  "previews": [
    {"methodFqn": "com.example.HomeScreenKt.HomeScreenPreview", "previewParams": {"widthDp": "360"}},
    {"methodFqn": "com.example.HomeScreenKt.HomeScreenPreview", "previewParams": {"widthDp": "600"}},
    {"methodFqn": "com.example.ProfileKt.ProfilePreview"}
  ]
}
`)
	previews, err := ParseListOutput(output)
	if err != nil {
		t.Fatalf("ParseListOutput: %v", err)
	}
	if len(previews) != 2 {
		t.Fatalf("previews = %+v, want 2 unique", previews)
	}
	if previews[0].FQN != "com.example.HomeScreenKt.HomeScreenPreview" || previews[0].File != "HomeScreen.kt" {
		t.Fatalf("first preview = %+v", previews[0])
	}
	if previews[1].File != "Profile.kt" {
		t.Fatalf("second preview = %+v", previews[1])
	}
}

func TestParseListOutputGlobalError(t *testing.T) {
	_, err := ParseListOutput([]byte(`{"success": false, "globalError": "Runfiles command failed", "previews": []}`))
	if err == nil || !strings.Contains(err.Error(), "Runfiles command failed") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseListOutputInvalid(t *testing.T) {
	if _, err := ParseListOutput([]byte("no json here")); err == nil {
		t.Fatal("expected an error for text output")
	}
}

func TestPreviewFile(t *testing.T) {
	cases := map[string]string{
		"com.example.HomeScreenKt.HomeScreenPreview": "HomeScreen.kt",
		"com.example.Outer$Inner.Preview":            "Outer.kt",
		"com.example.Screen.Helper.Preview":          "Helper.kt",
		"com.example.ScreenKt.Preview":               "Screen.kt",
		"":                                           "",
	}
	for fqn, want := range cases {
		if got := PreviewFile(fqn); got != want {
			t.Errorf("PreviewFile(%q) = %q, want %q", fqn, got, want)
		}
	}
}

func TestParseRenderOutput(t *testing.T) {
	output := []byte(`{
  "success": true,
  "results": [
    {"previewId": "a", "methodFqn": "com.example.HomeKt.HomePreview", "imagePath": "/tmp/a_0.png"},
    {"previewId": "b", "methodFqn": "com.example.HomeKt.HomePreview", "imagePath": "/tmp/a_1.png"}
  ]
}`)
	results, err := ParseRenderOutput(output)
	if err != nil {
		t.Fatalf("ParseRenderOutput: %v", err)
	}
	if len(results) != 2 || results[0].ImagePath != "/tmp/a_0.png" || results[1].ImagePath != "/tmp/a_1.png" {
		t.Fatalf("results = %+v", results)
	}
}

func TestParseRenderOutputFailure(t *testing.T) {
	_, err := ParseRenderOutput([]byte(`{"success": false, "error": "Validation error in com.nope.X"}`))
	if err == nil || !strings.Contains(err.Error(), "Validation error") {
		t.Fatalf("err = %v", err)
	}
	if _, err := ParseRenderOutput([]byte(`{"success": true, "results": []}`)); err == nil {
		t.Fatal("empty results should be an error")
	}
}

func TestRenderSpecArgs(t *testing.T) {
	spec := RenderSpec("/bin/android", "/project", ":app", "devDebug", "com.example.HomeKt.HomePreview", "/cache/dir", nil)
	args := strings.Join(spec.Args, " ")
	for _, want := range []string{"preview render", "-f json", "--fqn=com.example.HomeKt.HomePreview", "--output=/cache/dir", ":app@devDebug"} {
		if !strings.Contains(args, want) {
			t.Errorf("args %q missing %q", args, want)
		}
	}
	if spec.Dir != "/project" {
		t.Errorf("dir = %q", spec.Dir)
	}
}

func TestDefaultVariantPreservesFlavorCase(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{[]string{"devDebug", "prodDebug"}, "devDebug"},
		{[]string{"release", "debug"}, "debug"},
		{[]string{"freeDebug", "freeRelease"}, "freeDebug"},
		{nil, "debug"},
	}
	for _, tc := range cases {
		if got := DefaultVariant(tc.names); got != tc.want {
			t.Errorf("DefaultVariant(%v) = %q, want %q", tc.names, got, tc.want)
		}
	}
}

func TestListSpecArgs(t *testing.T) {
	spec := ListSpec("/bin/android", "/project", "app", "devDebug", false, nil)
	args := strings.Join(spec.Args, " ")
	for _, want := range []string{"preview list", "-f json", ":app@devDebug"} {
		if !strings.Contains(args, want) {
			t.Errorf("args %q missing %q", args, want)
		}
	}
	if strings.Contains(args, "--all") {
		t.Errorf("library scan should not include dependencies: %q", args)
	}
	allSpec := ListSpec("/bin/android", "/project", ":app", "devDebug", true, nil)
	if !strings.Contains(strings.Join(allSpec.Args, " "), "--all") {
		t.Errorf("app scan should include dependencies: %v", allSpec.Args)
	}
	noVariant := ListSpec("/bin/android", "/project", ":app", "", false, nil)
	if strings.Contains(strings.Join(noVariant.Args, " "), "@") {
		t.Errorf("empty variant should keep plain module reference: %v", noVariant.Args)
	}
}

func TestPreviewCachePathsUseFileFolder(t *testing.T) {
	root := CacheRoot("/home/u/.cache", "/tmp")
	if !strings.HasPrefix(root, filepath.Join("/home/u/.cache", "lightlaunchpad", "previews")) {
		t.Fatalf("root = %q", root)
	}
	a := PreviewDir(root, "/work/app", ":app", "debug", "Home.kt")
	b := PreviewDir(root, "/work/app", ":feature", "debug", "Home.kt")
	if a == b {
		t.Fatal("different modules must not share a cache directory")
	}
	if filepath.Base(a) != "Home.kt" {
		t.Fatalf("file folder = %q, want Home.kt", filepath.Base(a))
	}
	parent := filepath.Dir(a)
	if filepath.Base(parent) != "app-debug" {
		t.Fatalf("module folder = %q, want app-debug", filepath.Base(parent))
	}
	if !strings.Contains(filepath.Base(filepath.Dir(parent)), "app-") {
		t.Fatalf("project folder = %q", filepath.Base(filepath.Dir(parent)))
	}
	otherProject := PreviewDir(root, "/work/other", ":app", "debug", "Home.kt")
	if otherProject == a {
		t.Fatal("different projects must not share a cache directory")
	}
	otherFile := PreviewDir(root, "/work/app", ":app", "debug", "Profile.kt")
	if otherFile == a || filepath.Base(otherFile) != "Profile.kt" {
		t.Fatalf("other file dir = %q", otherFile)
	}
}

func TestCacheRootFallback(t *testing.T) {
	if got := CacheRoot("", "/tmp"); !strings.HasPrefix(got, filepath.Join("/tmp", "lightlaunchpad", "previews")) {
		t.Fatalf("fallback root = %q", got)
	}
}

func TestSafePreviewDirFallsBackWhenInsideProject(t *testing.T) {
	project := t.TempDir()
	userCache := filepath.Join(project, "cache")
	dir := SafePreviewDir(userCache, "/tmp/llp-temp", project, ":app", "debug", "Home.kt")
	if pathWithin(project, dir) {
		t.Fatalf("cache dir %q must stay outside the project %q", dir, project)
	}
	if !strings.HasPrefix(dir, CacheRoot("", "/tmp/llp-temp")) {
		t.Fatalf("dir = %q, want temp fallback", dir)
	}
}

func TestImagesListsPNGsSorted(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.png", "a.png", "notes.txt", filepath.Join("nested", "c.png")} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	images := Images(dir)
	if len(images) != 3 || filepath.Base(images[0]) != "a.png" || filepath.Base(images[1]) != "b.png" || filepath.Base(images[2]) != "c.png" {
		t.Fatalf("images = %v", images)
	}
	if Images(filepath.Join(dir, "missing")) != nil {
		t.Fatal("missing dir should return nil")
	}
}

func TestPreviewImagesFiltersByPreviewName(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"HomePreview.png",
		"HomePreview_0.png",
		"HomePreview_12.png",
		"HomePreview_extra.png",
		"HomePreview2_0.png",
		"OtherPreview_0.png",
		"notes.txt",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	images := PreviewImages(dir, "com.example.HomeKt.HomePreview")
	var names []string
	for _, path := range images {
		names = append(names, filepath.Base(path))
	}
	want := "HomePreview.png,HomePreview_0.png,HomePreview_12.png"
	if strings.Join(names, ",") != want {
		t.Fatalf("images = %v, want %s", names, want)
	}
	if got := PreviewImages(dir, "com.example.HomeKt.MissingPreview"); len(got) != 0 {
		t.Fatalf("missing preview images = %v", got)
	}
}

func TestOutputBaseUsesSafePreviewName(t *testing.T) {
	base := OutputBase("/cache/dir", "com.example.Outer$Inner.Home Preview")
	if want := filepath.Join("/cache/dir", "Home_Preview.png"); base != want {
		t.Fatalf("OutputBase = %q, want %q", base, want)
	}
	if got := PreviewName("com.example.HomeKt.HomePreview"); got != "HomePreview" {
		t.Fatalf("PreviewName = %q", got)
	}
	if got, want := OutputBase("/c", "com.example.:::"), filepath.Join("/c", "preview.png"); got != want {
		t.Fatalf("expected safe fallback name %q, got %q", want, got)
	}
	if got, want := OutputBase("/c", "com.example.Kt.Kt"), filepath.Join("/c", "Kt.png"); got != want {
		t.Fatalf("unexpected base %q, want %q", got, want)
	}
}

func TestPrunePreviewImagesOnlyTouchesThatPreview(t *testing.T) {
	dir := t.TempDir()
	fqn := "com.example.HomeKt.HomePreview"
	keep := filepath.Join(dir, "HomePreview_0.png")
	stale := filepath.Join(dir, "HomePreview_1.png")
	sibling := filepath.Join(dir, "OtherPreview_1.png")
	note := filepath.Join(dir, "notes.txt")
	for _, path := range []string{keep, stale, sibling, note} {
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := PrunePreviewImages(dir, fqn, []string{keep}); err != nil {
		t.Fatalf("PrunePreviewImages: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("kept image missing: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale image should be removed: %v", err)
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatalf("sibling preview image must stay: %v", err)
	}
	if _, err := os.Stat(note); err != nil {
		t.Fatalf("non-image file should stay: %v", err)
	}
}

func TestOpenCommandPerOS(t *testing.T) {
	cases := []struct {
		goos  string
		name  string
		first string
	}{
		{"darwin", "open", "open"},
		{"linux", "xdg-open", "xdg-open"},
		{"windows", "explorer", "explorer"},
	}
	for _, tc := range cases {
		name, args := OpenCommand(tc.goos, "/tmp/img.png")
		if name != tc.name {
			t.Errorf("%s opener = %q, want %q", tc.goos, name, tc.name)
		}
		if len(args) == 0 || args[len(args)-1] != "/tmp/img.png" {
			t.Errorf("%s args = %v", tc.goos, args)
		}
	}
}
