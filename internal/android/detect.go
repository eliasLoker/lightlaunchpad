package android

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"lightlaunchpad/internal/project"
)

const (
	CheckProject  = "project"
	CheckGradlew  = "gradlew"
	CheckJDK      = "jdk"
	CheckSDK      = "sdk"
	CheckAdb      = "adb"
	CheckEmulator = "emulator"
)

type Check struct {
	ID     string
	Label  string
	OK     bool
	Detail string
	Source string
	Hint   string
}

type Report struct {
	IsProject    bool
	SettingsFile string
	Checks       []Check
	SDKDir       string
	JDKHome      string
	AdbPath      string
	EmulatorPath string
	GradlewPath  string
}

type Env struct {
	GOOS         string
	Getenv       func(string) string
	LookPath     func(string) (string, error)
	Stat         func(string) (os.FileInfo, error)
	ReadFile     func(string) ([]byte, error)
	EvalSymlinks func(string) (string, error)
}

func OSEnv() Env {
	return Env{
		GOOS:         runtime.GOOS,
		Getenv:       os.Getenv,
		LookPath:     exec.LookPath,
		Stat:         os.Stat,
		ReadFile:     os.ReadFile,
		EvalSymlinks: filepath.EvalSymlinks,
	}
}

func Detect(dir, home string, env Env) Report {
	r := Report{}

	settings, isProject := project.SettingsFileWith(dir, env.Stat)
	r.IsProject = isProject
	r.SettingsFile = settings

	settingsCheck := Check{ID: CheckProject, Label: "settings.gradle", Hint: "Run from an Android project root"}
	if isProject {
		settingsCheck.Label = settings
		settingsCheck.OK = true
		settingsCheck.Hint = ""
	}
	r.Checks = append(r.Checks, settingsCheck)

	gradlewPath, gradlewOK, gradlewHint := resolveGradlew(dir, env)
	r.GradlewPath = gradlewPath
	r.Checks = append(r.Checks, Check{ID: CheckGradlew, Label: "gradlew", OK: gradlewOK, Hint: gradlewHint})

	jdkHome, jdkVersion, jdkSource, jdkOK := resolveJDK(env)
	r.JDKHome = jdkHome
	jdkCheck := Check{ID: CheckJDK, Label: "JDK", OK: jdkOK, Detail: jdkVersion, Source: jdkSource}
	if !jdkOK {
		jdkCheck.Hint = "Set JAVA_HOME or install a JDK"
	}
	r.Checks = append(r.Checks, jdkCheck)

	sdkDir, sdkSource, sdkOK := resolveSDK(dir, home, env)
	r.SDKDir = sdkDir
	sdkCheck := Check{ID: CheckSDK, Label: "SDK", OK: sdkOK, Source: sdkSource}
	if !sdkOK {
		sdkCheck.Hint = "Set ANDROID_HOME or sdk.dir in local.properties"
	}
	r.Checks = append(r.Checks, sdkCheck)

	adbPath, adbOK, adbSource := resolveTool("adb", "platform-tools", sdkDir, env)
	r.AdbPath = adbPath
	adbCheck := Check{ID: CheckAdb, Label: "adb", OK: adbOK, Source: adbSource}
	if !adbOK {
		adbCheck.Hint = "Install platform-tools"
	}
	r.Checks = append(r.Checks, adbCheck)

	emulatorPath, emulatorOK, emulatorSource := resolveTool("emulator", "emulator", sdkDir, env)
	r.EmulatorPath = emulatorPath
	emulatorCheck := Check{ID: CheckEmulator, Label: "emulator", OK: emulatorOK, Source: emulatorSource}
	if !emulatorOK {
		emulatorCheck.Hint = "Install emulator"
	}
	r.Checks = append(r.Checks, emulatorCheck)

	return r
}

func (r Report) ChecksFor(platform project.Platform) []Check {
	if platform != project.PlatformDesktop {
		return r.Checks
	}
	return r.GradleChecks()
}

func (r Report) GradleChecks() []Check {
	out := make([]Check, 0, len(r.Checks))
	for _, c := range r.Checks {
		if c.ID == CheckSDK || c.ID == CheckAdb || c.ID == CheckEmulator {
			continue
		}
		out = append(out, c)
	}
	return out
}

func (r Report) FailedChecks(platform project.Platform) int {
	failed := 0
	for _, c := range r.ChecksFor(platform) {
		if !c.OK {
			failed++
		}
	}
	return failed
}

func (r Report) SyncReady() (bool, string) {
	if !r.IsProject {
		return false, "Not an Android project"
	}
	for _, c := range r.Checks {
		if c.ID == CheckAdb || c.ID == CheckEmulator || c.OK {
			continue
		}
		if c.Hint != "" {
			return false, c.Label + ": " + c.Hint
		}
		return false, c.Label + " missing"
	}
	return true, ""
}

func (r Report) GradleReady() (bool, string) {
	if !r.IsProject {
		return false, "Not an Android project"
	}
	for _, c := range r.GradleChecks() {
		if c.OK {
			continue
		}
		if c.Hint != "" {
			return false, c.Label + ": " + c.Hint
		}
		return false, c.Label + " missing"
	}
	return true, ""
}

func (r Report) DesktopReady() (bool, string) {
	return r.GradleReady()
}

func (r Report) RunReady() (bool, string) {
	if !r.IsProject {
		return false, "Not an Android project"
	}
	for _, c := range r.Checks {
		if c.ID == CheckEmulator || c.OK {
			continue
		}
		if c.Hint != "" {
			return false, c.Label + ": " + c.Hint
		}
		return false, c.Label + " missing"
	}
	return true, ""
}

func GradleEnv(r Report, base []string) []string {
	return gradleEnv(r, base, runtime.GOOS)
}

func gradleEnv(r Report, base []string, goos string) []string {
	env := base
	caseInsensitive := goos == "windows"
	if r.SDKDir != "" {
		env = setEnv(env, "ANDROID_HOME", r.SDKDir, caseInsensitive)
		env = setEnv(env, "ANDROID_SDK_ROOT", r.SDKDir, caseInsensitive)
	}
	if r.JDKHome != "" {
		env = setEnv(env, "JAVA_HOME", r.JDKHome, caseInsensitive)
	}
	return env
}

func setEnv(env []string, key, value string, caseInsensitive bool) []string {
	out := make([]string, 0, len(env)+1)
	replaced := false
	for _, kv := range env {
		name, _, found := strings.Cut(kv, "=")
		matches := found && name == key
		if found && caseInsensitive {
			matches = strings.EqualFold(name, key)
		}
		if !matches {
			out = append(out, kv)
			continue
		}
		if !replaced {
			out = append(out, key+"="+value)
			replaced = true
		}
	}
	if !replaced {
		out = append(out, key+"="+value)
	}
	return out
}

func GradleCommand(gradlewPath string, args []string) (string, []string) {
	return gradleCommand(runtime.GOOS, gradlewPath, args)
}

func gradleCommand(goos, gradlewPath string, args []string) (string, []string) {
	if goos != "windows" {
		return gradlewPath, args
	}
	commandArgs := make([]string, 0, len(args)+4)
	commandArgs = append(commandArgs, "/d", "/c", "call", gradlewPath)
	commandArgs = append(commandArgs, args...)
	return "cmd.exe", commandArgs
}

func envGOOS(env Env) string {
	if env.GOOS != "" {
		return env.GOOS
	}
	return runtime.GOOS
}

func resolveGradlew(dir string, env Env) (string, bool, string) {
	if dir == "" {
		return "", false, "Generate the Gradle wrapper"
	}
	name := "gradlew"
	if envGOOS(env) == "windows" {
		name = "gradlew.bat"
	}
	path := filepath.Join(dir, name)
	info, err := env.Stat(path)
	if err != nil || info.IsDir() {
		return "", false, "Generate the Gradle wrapper"
	}
	if envGOOS(env) != "windows" && info.Mode()&0o111 == 0 {
		return path, false, "Run chmod +x gradlew"
	}
	return path, true, ""
}

func resolveJDK(env Env) (home, version, source string, ok bool) {
	if jh := strings.TrimSpace(env.Getenv("JAVA_HOME")); jh != "" && isDir(jh, env) {
		return jh, javaVersion(jh, env), "JAVA_HOME", true
	}
	javaPath, err := env.LookPath("java")
	if err != nil || javaPath == "" {
		return "", "", "", false
	}
	resolved := javaPath
	if env.EvalSymlinks != nil {
		if rp, err := env.EvalSymlinks(javaPath); err == nil {
			resolved = rp
		}
	}
	jh := filepath.Dir(filepath.Dir(resolved))
	return jh, javaVersion(jh, env), "PATH", true
}

func javaVersion(home string, env Env) string {
	data, err := env.ReadFile(filepath.Join(home, "release"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found || key != "JAVA_VERSION" {
			continue
		}
		version := strings.Trim(value, `"`)
		return majorVersion(version)
	}
	return ""
}

func majorVersion(version string) string {
	if version == "" {
		return ""
	}
	parts := strings.Split(version, ".")
	if parts[0] == "1" && len(parts) > 1 {
		return parts[1]
	}
	return parts[0]
}

func resolveSDK(dir, home string, env Env) (string, string, bool) {
	if dir != "" {
		if data, err := env.ReadFile(filepath.Join(dir, "local.properties")); err == nil {
			value := propertyValue(string(data), "sdk.dir")
			if value != "" && envGOOS(env) == "windows" {
				value = unescapeProperty(value)
			}
			if isDir(value, env) {
				return value, "local.properties", true
			}
		}
	}
	for _, key := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if value := strings.TrimSpace(env.Getenv(key)); value != "" && isDir(value, env) {
			return value, key, true
		}
	}
	defaultDir := defaultSDKDir(home, env)
	if defaultDir != "" && isDir(defaultDir, env) {
		return defaultDir, "default", true
	}
	return "", "", false
}

func defaultSDKDir(home string, env Env) string {
	switch envGOOS(env) {
	case "windows":
		if local := strings.TrimSpace(env.Getenv("LOCALAPPDATA")); local != "" {
			return filepath.Join(local, "Android", "Sdk")
		}
		if home != "" {
			return filepath.Join(home, "AppData", "Local", "Android", "Sdk")
		}
	case "darwin":
		if home != "" {
			return filepath.Join(home, "Library", "Android", "sdk")
		}
	default:
		if home != "" {
			return filepath.Join(home, "Android", "Sdk")
		}
	}
	return ""
}

func propertyValue(content, name string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(key) != name {
			continue
		}
		return strings.TrimSpace(value)
	}
	return ""
}

func unescapeProperty(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' || i+1 >= len(value) {
			out.WriteByte(value[i])
			continue
		}
		i++
		switch value[i] {
		case '\\', ':', '=', ' ':
			out.WriteByte(value[i])
		case 't':
			out.WriteByte('\t')
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 'f':
			out.WriteByte('\f')
		case 'u':
			if i+4 < len(value) {
				if code, err := strconv.ParseUint(value[i+1:i+5], 16, 16); err == nil {
					out.WriteRune(rune(code))
					i += 4
					continue
				}
			}
			out.WriteByte('u')
		default:
			out.WriteByte(value[i])
		}
	}
	return out.String()
}

func resolveTool(name, sdkSubdir, sdkDir string, env Env) (string, bool, string) {
	filename := name
	if envGOOS(env) == "windows" {
		filename += ".exe"
	}
	if sdkDir != "" {
		path := filepath.Join(sdkDir, sdkSubdir, filename)
		if isExecutable(path, env) {
			return path, true, "SDK"
		}
	}
	if path, err := env.LookPath(filename); err == nil && path != "" {
		return path, true, "PATH"
	}
	return "", false, ""
}

func isDir(path string, env Env) bool {
	info, err := env.Stat(path)
	return err == nil && info.IsDir()
}

func isExecutable(path string, env Env) bool {
	info, err := env.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if envGOOS(env) == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}
