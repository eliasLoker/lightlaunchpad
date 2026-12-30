package android

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeFile struct {
	name    string
	mode    os.FileMode
	content string
	dir     bool
}

func (f fakeFile) Name() string       { return f.name }
func (f fakeFile) Size() int64        { return int64(len(f.content)) }
func (f fakeFile) Mode() os.FileMode  { return f.mode }
func (f fakeFile) ModTime() time.Time { return time.Time{} }
func (f fakeFile) IsDir() bool        { return f.dir }
func (f fakeFile) Sys() any           { return nil }

type fakeEnv struct {
	files  map[string]fakeFile
	env    map[string]string
	lookup map[string]string
}

func newFakeEnv() *fakeEnv {
	return &fakeEnv{
		files:  map[string]fakeFile{},
		env:    map[string]string{},
		lookup: map[string]string{},
	}
}

func (f *fakeEnv) dir(path string) {
	f.files[path] = fakeFile{name: filepath.Base(path), mode: os.ModeDir | 0o755, dir: true}
}

func (f *fakeEnv) file(path, content string, mode os.FileMode) {
	f.files[path] = fakeFile{name: filepath.Base(path), mode: mode, content: content}
}

func (f *fakeEnv) envFunc() Env {
	return Env{
		GOOS:   "darwin",
		Getenv: func(k string) string { return f.env[k] },
		LookPath: func(name string) (string, error) {
			if p, ok := f.lookup[name]; ok {
				return p, nil
			}
			return "", errors.New("not found")
		},
		Stat: func(path string) (os.FileInfo, error) {
			if e, ok := f.files[path]; ok {
				return e, nil
			}
			return nil, os.ErrNotExist
		},
		ReadFile: func(path string) ([]byte, error) {
			if e, ok := f.files[path]; ok && !e.dir {
				return []byte(e.content), nil
			}
			return nil, os.ErrNotExist
		},
		EvalSymlinks: func(path string) (string, error) { return path, nil },
	}
}

const projectDir = "/proj"
const homeDir = "/home/user"
const sdkDir = "/sdk"

func TestDetectFullProject(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle.kts"), "", 0o644)
	f.file(filepath.Join(projectDir, "gradlew"), "", 0o755)
	f.dir(sdkDir)
	f.dir(filepath.Join(sdkDir, "platform-tools"))
	f.file(filepath.Join(sdkDir, "platform-tools", "adb"), "", 0o755)
	f.dir(filepath.Join(sdkDir, "emulator"))
	f.file(filepath.Join(sdkDir, "emulator", "emulator"), "", 0o755)
	jdkHome := "/jdk"
	f.env["JAVA_HOME"] = jdkHome
	f.dir(jdkHome)
	f.file(filepath.Join(jdkHome, "release"), "JAVA_VERSION=\"17.0.9\"\n", 0o644)
	f.env["ANDROID_HOME"] = sdkDir

	r := Detect(projectDir, homeDir, f.envFunc())
	if !r.IsProject {
		t.Fatal("expected project root")
	}
	ok, reason := r.SyncReady()
	if !ok {
		t.Fatalf("SyncReady() = false, %q", reason)
	}

	want := map[string]struct {
		ok     bool
		source string
		detail string
	}{
		CheckProject:  {true, "", ""},
		CheckGradlew:  {true, "", ""},
		CheckJDK:      {true, "JAVA_HOME", "17"},
		CheckSDK:      {true, "ANDROID_HOME", ""},
		CheckAdb:      {true, "SDK", ""},
		CheckEmulator: {true, "SDK", ""},
	}
	for _, c := range r.Checks {
		w, found := want[c.ID]
		if !found {
			t.Errorf("unexpected check %q", c.ID)
			continue
		}
		if c.OK != w.ok || c.Source != w.source || c.Detail != w.detail {
			t.Errorf("%s = {ok:%v source:%q detail:%q}, want %+v", c.ID, c.OK, c.Source, c.Detail, w)
		}
		delete(want, c.ID)
	}
	if len(want) != 0 {
		t.Errorf("missing checks: %v", want)
	}
	if r.AdbPath != filepath.Join(sdkDir, "platform-tools", "adb") {
		t.Errorf("AdbPath = %q", r.AdbPath)
	}
	if r.EmulatorPath != filepath.Join(sdkDir, "emulator", "emulator") {
		t.Errorf("EmulatorPath = %q", r.EmulatorPath)
	}
	if r.GradlewPath != filepath.Join(projectDir, "gradlew") {
		t.Errorf("GradlewPath = %q", r.GradlewPath)
	}
}

func TestDetectNotProject(t *testing.T) {
	f := newFakeEnv()
	f.dir("/other")

	r := Detect("/other", homeDir, f.envFunc())
	if r.IsProject {
		t.Fatal("expected not a project")
	}
	if ok, _ := r.SyncReady(); ok {
		t.Fatal("Sync must not be ready outside a project")
	}
	first := r.Checks[0]
	if first.ID != CheckProject || first.OK || first.Hint == "" {
		t.Errorf("project check = %+v", first)
	}
}

func TestRunReadyRequiresAdbButNotEmulator(t *testing.T) {
	ready := Report{IsProject: true, Checks: []Check{
		{ID: CheckProject, OK: true},
		{ID: CheckGradlew, OK: true},
		{ID: CheckJDK, OK: true},
		{ID: CheckSDK, OK: true},
		{ID: CheckAdb, OK: true},
		{ID: CheckEmulator, OK: false, Hint: "Install emulator"},
	}}
	if ok, reason := ready.RunReady(); !ok {
		t.Fatalf("RunReady() = false, %q; emulator is not required for a connected device", reason)
	}
	noAdb := ready
	noAdb.Checks = append([]Check(nil), ready.Checks...)
	noAdb.Checks[4] = Check{ID: CheckAdb, Label: "adb", OK: false, Hint: "Install platform-tools"}
	if ok, reason := noAdb.RunReady(); ok || !strings.Contains(reason, "adb") || !strings.Contains(reason, "Install platform-tools") {
		t.Fatalf("RunReady() = %v, %q", ok, reason)
	}
}

func TestDetectMissingToolsHaveHints(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	f.file(filepath.Join(projectDir, "gradlew"), "", 0o644)
	f.dir(sdkDir)
	f.env["ANDROID_SDK_ROOT"] = sdkDir

	r := Detect(projectDir, homeDir, f.envFunc())
	checks := map[string]Check{}
	for _, c := range r.Checks {
		checks[c.ID] = c
	}
	if checks[CheckGradlew].OK || !strings.Contains(checks[CheckGradlew].Hint, "chmod") {
		t.Errorf("gradlew check = %+v", checks[CheckGradlew])
	}
	if checks[CheckJDK].OK || checks[CheckJDK].Hint == "" {
		t.Errorf("jdk check = %+v", checks[CheckJDK])
	}
	if !checks[CheckSDK].OK || checks[CheckSDK].Source != "ANDROID_SDK_ROOT" {
		t.Errorf("sdk check = %+v", checks[CheckSDK])
	}
	if checks[CheckAdb].OK || checks[CheckAdb].Hint != "Install platform-tools" {
		t.Errorf("adb check = %+v", checks[CheckAdb])
	}
	if ok, reason := r.SyncReady(); ok || !strings.Contains(reason, "gradlew") {
		t.Errorf("SyncReady() = %v, %q", ok, reason)
	}
}

func TestDetectSDKResolutionOrder(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	f.dir("/sdk-local")
	f.dir("/sdk-home")
	f.dir("/sdk-root")
	f.file(filepath.Join(projectDir, "local.properties"), "sdk.dir=/sdk-local\n", 0o644)
	f.env["ANDROID_HOME"] = "/sdk-home"
	f.env["ANDROID_SDK_ROOT"] = "/sdk-root"

	r := Detect(projectDir, homeDir, f.envFunc())
	if r.SDKDir != "/sdk-local" {
		t.Errorf("SDK from local.properties = %q", r.SDKDir)
	}
	sdk := findCheck(t, r, CheckSDK)
	if sdk.Source != "local.properties" {
		t.Errorf("source = %q", sdk.Source)
	}

	f.files[filepath.Join(projectDir, "local.properties")] = fakeFile{name: "local.properties", mode: 0o644, content: "sdk.dir=/missing\n"}
	r = Detect(projectDir, homeDir, f.envFunc())
	if r.SDKDir != "/sdk-home" {
		t.Errorf("SDK fallback to ANDROID_HOME = %q", r.SDKDir)
	}
}

func TestDetectSDKDefault(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	f.dir(filepath.Join(homeDir, "Library", "Android", "sdk"))

	r := Detect(projectDir, homeDir, f.envFunc())
	sdk := findCheck(t, r, CheckSDK)
	if !sdk.OK || sdk.Source != "default" {
		t.Errorf("sdk check = %+v", sdk)
	}
}

func TestResolveGradlewWindows(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "gradlew.bat"), "", 0o644)
	env := f.envFunc()
	env.GOOS = "windows"

	path, ok, hint := resolveGradlew(projectDir, env)
	if !ok || hint != "" {
		t.Fatalf("resolveGradlew() = %q, %v, %q", path, ok, hint)
	}
	if want := filepath.Join(projectDir, "gradlew.bat"); path != want {
		t.Errorf("gradlew path = %q, want %q", path, want)
	}
}

func TestResolveGradlewWindowsRequiresBatchFile(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "gradlew"), "", 0o755)
	env := f.envFunc()
	env.GOOS = "windows"

	path, ok, hint := resolveGradlew(projectDir, env)
	if ok || path != "" || hint != "Generate the Gradle wrapper" {
		t.Fatalf("resolveGradlew() = %q, %v, %q", path, ok, hint)
	}
}

func TestGradleCommandWindows(t *testing.T) {
	args := []string{
		":app:assembleDebug",
		"--init-script", `C:\Users\A B\AppData\Local\Temp\init.gradle`,
	}
	original := append([]string(nil), args...)

	path, got := gradleCommand("windows", `C:\Users\A B\gradlew.bat`, args)
	if path != "cmd.exe" {
		t.Errorf("command path = %q, want cmd.exe", path)
	}
	want := []string{
		"/d", "/c", "call", `C:\Users\A B\gradlew.bat`,
		":app:assembleDebug",
		"--init-script", `C:\Users\A B\AppData\Local\Temp\init.gradle`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("command args = %q, want %q", got, want)
	}
	if strings.Join(args, "\n") != strings.Join(original, "\n") {
		t.Errorf("GradleCommand modified args: %q", args)
	}
}

func TestGradleCommandOtherPlatforms(t *testing.T) {
	args := []string{":app:assembleDebug", "--console=plain"}
	path, got := gradleCommand("darwin", "/project/gradlew", args)

	if path != "/project/gradlew" {
		t.Errorf("command path = %q", path)
	}
	if strings.Join(got, "\n") != strings.Join(args, "\n") {
		t.Errorf("command args = %q, want %q", got, args)
	}
}

func TestDetectJDKFromPath(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	jdk := filepath.Join("opt", "jdk")
	f.dir(jdk)
	f.file(filepath.Join(jdk, "release"), "JAVA_VERSION=\"21.0.2\"\n", 0o644)
	javaPath := filepath.Join(jdk, "bin", "java")
	f.file(javaPath, "", 0o755)
	f.lookup["java"] = javaPath

	r := Detect(projectDir, homeDir, f.envFunc())
	jdkCheck := findCheck(t, r, CheckJDK)
	if !jdkCheck.OK || jdkCheck.Source != "PATH" || jdkCheck.Detail != "21" {
		t.Errorf("jdk check = %+v", jdkCheck)
	}
	if r.JDKHome != jdk {
		t.Errorf("JDKHome = %q", r.JDKHome)
	}
}

func TestDetectAdbFallsBackToPath(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	f.dir(sdkDir)
	f.env["ANDROID_HOME"] = sdkDir
	f.lookup["adb"] = "/usr/local/bin/adb"

	r := Detect(projectDir, homeDir, f.envFunc())
	adb := findCheck(t, r, CheckAdb)
	if !adb.OK || adb.Source != "PATH" {
		t.Errorf("adb check = %+v", adb)
	}
	if r.AdbPath != "/usr/local/bin/adb" {
		t.Errorf("AdbPath = %q", r.AdbPath)
	}
}

func TestDetectSDKDefaultWindows(t *testing.T) {
	f := newFakeEnv()
	f.dir(projectDir)
	f.file(filepath.Join(projectDir, "settings.gradle"), "", 0o644)
	local := "/local"
	f.env["LOCALAPPDATA"] = local
	f.dir(filepath.Join(local, "Android", "Sdk"))
	f.dir(filepath.Join(homeDir, "Android", "Sdk"))
	env := f.envFunc()
	env.GOOS = "windows"

	r := Detect(projectDir, homeDir, env)
	sdk := findCheck(t, r, CheckSDK)
	if !sdk.OK || sdk.Source != "default" {
		t.Fatalf("sdk check = %+v", sdk)
	}
	if want := filepath.Join(local, "Android", "Sdk"); r.SDKDir != want {
		t.Errorf("SDKDir = %q, want %q", r.SDKDir, want)
	}
}

func TestDetectEscapedSDKFromLocalPropertiesWindows(t *testing.T) {
	f := newFakeEnv()
	projectPath := "project"
	f.dir(projectPath)
	sdk := `C:\Users\Alice\AppData\Local\Android\Sdk`
	f.dir(sdk)
	f.file(
		filepath.Join(projectPath, "local.properties"),
		`sdk.dir=C\:\\Users\\Alice\\AppData\\Local\\Android\\Sdk`+"\n",
		0o644,
	)
	env := f.envFunc()
	env.GOOS = "windows"

	r := Detect(projectPath, homeDir, env)
	sdkCheck := findCheck(t, r, CheckSDK)
	if !sdkCheck.OK || sdkCheck.Source != "local.properties" {
		t.Fatalf("sdk check = %+v", sdkCheck)
	}
	if r.SDKDir != sdk {
		t.Errorf("SDKDir = %q, want %q", r.SDKDir, sdk)
	}
}

func TestResolveToolsWindows(t *testing.T) {
	f := newFakeEnv()
	sdk := "sdk"
	adbExpected := filepath.Join(sdk, "platform-tools", "adb.exe")
	emulatorExpected := filepath.Join(sdk, "emulator", "emulator.exe")
	f.file(adbExpected, "", 0o644)
	f.file(emulatorExpected, "", 0o644)
	env := f.envFunc()
	env.GOOS = "windows"

	adbPath, adbOK, adbSource := resolveTool("adb", "platform-tools", sdk, env)
	if !adbOK || adbSource != "SDK" || adbPath != adbExpected {
		t.Errorf("adb = %q, %v, %q", adbPath, adbOK, adbSource)
	}
	emulatorPath, emulatorOK, emulatorSource := resolveTool("emulator", "emulator", sdk, env)
	if !emulatorOK || emulatorSource != "SDK" || emulatorPath != emulatorExpected {
		t.Errorf("emulator = %q, %v, %q", emulatorPath, emulatorOK, emulatorSource)
	}
}

func TestResolveToolsWindowsFromPath(t *testing.T) {
	f := newFakeEnv()
	f.lookup["adb.exe"] = "/tools/adb.exe"
	env := f.envFunc()
	env.GOOS = "windows"

	path, ok, source := resolveTool("adb", "platform-tools", "", env)
	if !ok || source != "PATH" || path != "/tools/adb.exe" {
		t.Errorf("adb = %q, %v, %q", path, ok, source)
	}
}

func TestGradleEnvCaseInsensitiveWindows(t *testing.T) {
	base := []string{
		"Path=/usr/bin",
		"Java_Home=/old-jdk",
		"JAVA_HOME=/older-jdk",
		"android_home=/old-sdk",
		"KEEP=1",
	}
	got := gradleEnv(Report{SDKDir: `C:\sdk`, JDKHome: `C:\jdk`}, base, "windows")
	joined := strings.Join(got, "\n")
	for _, want := range []string{
		"JAVA_HOME=C:\\jdk",
		"ANDROID_HOME=C:\\sdk",
		"ANDROID_SDK_ROOT=C:\\sdk",
		"Path=/usr/bin",
		"KEEP=1",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("env missing %q:\n%s", want, joined)
		}
	}
	for _, old := range []string{"/old-jdk", "/older-jdk", "/old-sdk"} {
		if strings.Contains(joined, old) {
			t.Errorf("old value %q kept:\n%s", old, joined)
		}
	}
	if strings.Count(joined, "JAVA_HOME=") != 1 {
		t.Errorf("JAVA_HOME duplicated:\n%s", joined)
	}
}

func TestSetEnvCaseSensitivity(t *testing.T) {
	got := setEnv([]string{"Path=/old", "PATH=/older"}, "PATH", "/new", true)
	if len(got) != 1 || got[0] != "PATH=/new" {
		t.Errorf("case-insensitive env = %q", got)
	}
	got = setEnv([]string{"path=/old"}, "PATH", "/new", false)
	if len(got) != 2 || got[0] != "path=/old" || got[1] != "PATH=/new" {
		t.Errorf("case-sensitive env = %q", got)
	}
}

func TestGradleEnvOverridesSDKAndJDK(t *testing.T) {
	base := []string{"PATH=/usr/bin", "ANDROID_HOME=/old", "ANDROID_SDK_ROOT=/old"}
	got := GradleEnv(Report{SDKDir: "/sdk", JDKHome: "/jdk"}, base)
	joined := strings.Join(got, "\n")
	for _, want := range []string{"ANDROID_HOME=/sdk", "ANDROID_SDK_ROOT=/sdk", "JAVA_HOME=/jdk", "PATH=/usr/bin"} {
		if !strings.Contains(joined, want) {
			t.Errorf("env missing %q:\n%s", want, joined)
		}
	}
	if strings.Count(joined, "ANDROID_HOME=") != 1 {
		t.Errorf("ANDROID_HOME duplicated:\n%s", joined)
	}
	if strings.Contains(joined, "/old") {
		t.Errorf("old value kept:\n%s", joined)
	}
}

func findCheck(t *testing.T, r Report, id string) Check {
	t.Helper()
	for _, c := range r.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("check %q not found", id)
	return Check{}
}

func TestDesktopReadySkipsSDKAndAndroidTools(t *testing.T) {
	report := Report{
		IsProject: true,
		Checks: []Check{
			{ID: CheckGradlew, Label: "gradlew", OK: true},
			{ID: CheckJDK, Label: "JDK", OK: true},
			{ID: CheckSDK, Label: "SDK", Hint: "Set ANDROID_HOME"},
			{ID: CheckAdb, Label: "adb", Hint: "Install platform-tools"},
			{ID: CheckEmulator, Label: "emulator", Hint: "Install emulator"},
		},
	}
	if ok, reason := report.DesktopReady(); !ok {
		t.Fatalf("desktop ready = false: %s", reason)
	}
	if ok, reason := report.GradleReady(); !ok {
		t.Fatalf("gradle ready = false: %s", reason)
	}
	if ok, _ := report.SyncReady(); ok {
		t.Fatal("Android sync must still require the SDK")
	}
	if checks := report.GradleChecks(); len(checks) != 2 {
		t.Fatalf("gradle checks = %d, want gradlew and JDK", len(checks))
	}
	report.Checks[1].OK = false
	report.Checks[1].Hint = "Set JAVA_HOME or install a JDK"
	if ok, reason := report.DesktopReady(); ok || !strings.Contains(reason, "JDK") {
		t.Fatalf("desktop readiness without JDK = %v, %q", ok, reason)
	}
	if ok, reason := report.GradleReady(); ok || !strings.Contains(reason, "JDK") {
		t.Fatalf("gradle readiness without JDK = %v, %q", ok, reason)
	}
}
