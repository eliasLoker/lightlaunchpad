package androidcli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/runner"
)

const sampleTemplateList = `Template name               Template description            Tags
empty-activity (default)    Empty Activity                  compose,activity,agp-9
empty-activity-lightbuild   Empty Activity (Experimental)   compose,activity,lightbuild
`

func TestParseTemplateList(t *testing.T) {
	templates, err := ParseTemplateList(sampleTemplateList)
	if err != nil {
		t.Fatalf("ParseTemplateList error: %v", err)
	}
	want := []Template{
		{
			Name:        "empty-activity",
			Description: "Empty Activity",
			Tags:        []string{"compose", "activity", "agp-9"},
			Default:     true,
		},
		{
			Name:        "empty-activity-lightbuild",
			Description: "Empty Activity (Experimental)",
			Tags:        []string{"compose", "activity", "lightbuild"},
		},
	}
	if !reflect.DeepEqual(templates, want) {
		t.Fatalf("templates = %+v, want %+v", templates, want)
	}
}

func TestParseTemplateListTwoColumns(t *testing.T) {
	output := "Template name     Template description\nbasic (default)   Empty project\n"
	templates, err := ParseTemplateList(output)
	if err != nil {
		t.Fatalf("ParseTemplateList error: %v", err)
	}
	want := []Template{{Name: "basic", Description: "Empty project", Default: true}}
	if !reflect.DeepEqual(templates, want) {
		t.Fatalf("templates = %+v, want %+v", templates, want)
	}
}

func TestParseTemplateListSkipsBannerAndSeparators(t *testing.T) {
	output := "Checking for updates...\nTemplate name      Template description      Tags\n-------------      --------------------      ----\napp (default)      Basic app                 android\n"
	templates, err := ParseTemplateList(output)
	if err != nil {
		t.Fatalf("ParseTemplateList error: %v", err)
	}
	if len(templates) != 1 || templates[0].Name != "app" || !templates[0].Default {
		t.Fatalf("templates = %+v", templates)
	}
}

func TestParseTemplateListUnexpectedOutput(t *testing.T) {
	for _, output := range []string{"", "no table here\n", "Template name   Template description\n"} {
		if templates, err := ParseTemplateList(output); err == nil {
			t.Fatalf("ParseTemplateList(%q) = %+v, want error", output, templates)
		}
	}
}

func TestListTemplatesRunsCreateList(t *testing.T) {
	var gotPath string
	var gotArgs []string
	templates, err := ListTemplates(Env{
		Run: func(path string, args ...string) (string, error) {
			gotPath = path
			gotArgs = append([]string(nil), args...)
			return sampleTemplateList, nil
		},
	}, "/usr/local/bin/android")
	if err != nil {
		t.Fatalf("ListTemplates error: %v", err)
	}
	if gotPath != "/usr/local/bin/android" {
		t.Fatalf("path = %q", gotPath)
	}
	wantArgs := []string{"--no-metrics", "create", "--list"}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("args = %v, want %v", gotArgs, wantArgs)
	}
	if len(templates) != 2 || !templates[0].Default {
		t.Fatalf("templates = %+v", templates)
	}
}

func TestListTemplatesFallsBackOnUnexpectedOutput(t *testing.T) {
	templates, err := ListTemplates(Env{
		Run: func(string, ...string) (string, error) { return "Welcome to Android CLI\n", nil },
	}, "/usr/local/bin/android")
	if err != nil {
		t.Fatalf("ListTemplates error: %v", err)
	}
	if !reflect.DeepEqual(templates, DefaultTemplates()) {
		t.Fatalf("templates = %+v, want default fallback", templates)
	}
}

func TestListTemplatesReturnsRunFailure(t *testing.T) {
	_, err := ListTemplates(Env{
		Run: func(string, ...string) (string, error) { return "unknown command create", errors.New("exit status 2") },
	}, "/usr/local/bin/android")
	if err == nil || !strings.Contains(err.Error(), "unknown command create") {
		t.Fatalf("err = %v, want create failure reason", err)
	}
	_, err = ListTemplates(Env{}, "/usr/local/bin/android")
	if err == nil || !strings.Contains(err.Error(), "runner") {
		t.Fatalf("err = %v, want missing runner error", err)
	}
	_, err = ListTemplates(Env{}, "")
	if err == nil || !strings.Contains(err.Error(), "path") {
		t.Fatalf("err = %v, want empty path error", err)
	}
}

func TestCreateArgs(t *testing.T) {
	opts := CreateOptions{
		Template:      "empty-activity",
		Name:          "My App",
		ApplicationID: "com.example.myapp",
		Dir:           "/tmp/my-app",
		SDKPath:       "/Users/dev/Library/Android/sdk",
	}
	want := []string{
		"--no-metrics",
		"--sdk=/Users/dev/Library/Android/sdk",
		"create",
		"empty-activity",
		"--name=My App",
		"--application-id=com.example.myapp",
		"--namespace=com.example.myapp",
		"--output=/tmp/my-app",
	}
	if got := CreateArgs(opts); !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
}

func TestCreateArgsOmitsDefaultTemplateNamespaceAndSDK(t *testing.T) {
	opts := CreateOptions{
		Name:          "Demo",
		ApplicationID: "com.example.demo",
		Namespace:     "com.example.custom",
		Dir:           ".",
	}
	want := []string{
		"--no-metrics",
		"create",
		"--name=Demo",
		"--application-id=com.example.demo",
		"--namespace=com.example.custom",
		"--output=.",
	}
	if got := CreateArgs(opts); !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
}

func TestCreateSpecValidatesRequiredFields(t *testing.T) {
	valid := CreateOptions{Path: "/bin/android", Dir: t.TempDir(), Name: "App", ApplicationID: "com.example.app"}
	if _, err := CreateSpec(valid); err != nil {
		t.Fatalf("CreateSpec(valid) error: %v", err)
	}
	missingPath := valid
	missingPath.Path = ""
	if _, err := CreateSpec(missingPath); err == nil {
		t.Fatal("CreateSpec with empty path: want error")
	}
	missingName := valid
	missingName.Name = "   "
	if _, err := CreateSpec(missingName); err == nil {
		t.Fatal("CreateSpec with empty name: want error")
	}
	missingID := valid
	missingID.ApplicationID = ""
	if _, err := CreateSpec(missingID); err == nil {
		t.Fatal("CreateSpec with empty application id: want error")
	}
}

func TestStartCreateStreamsOutputAndArgs(t *testing.T) {
	script, logPath := fakeAndroidScript(t, `echo "Creating project"; echo "warning" >&2`)
	dir := t.TempDir()
	session, err := StartCreate(CreateOptions{
		Path:          script,
		Dir:           dir,
		Env:           append(os.Environ(), "LOG="+logPath),
		Template:      "empty-activity",
		Name:          "My App",
		ApplicationID: "com.example.myapp",
		SDKPath:       "/sdk",
	})
	if err != nil {
		t.Fatalf("StartCreate error: %v", err)
	}
	var stdout, stderr []string
	var result runner.Result
	timeout := time.After(5 * time.Second)
	for {
		select {
		case <-timeout:
			session.Cancel()
			t.Fatal("create did not finish")
		case event, ok := <-session.Events():
			if !ok {
				t.Fatal("events closed without exit")
			}
			if event.Kind == runner.KindLine {
				if event.Source == runner.SourceStdout {
					stdout = append(stdout, event.Line)
				} else {
					stderr = append(stderr, event.Line)
				}
				continue
			}
			result = event.Result
			goto done
		}
	}
done:
	if result.Err != nil || result.ExitCode != 0 || result.Canceled {
		t.Fatalf("result = %+v, want clean success", result)
	}
	if !reflect.DeepEqual(stdout, []string{"Creating project"}) {
		t.Fatalf("stdout = %v", stdout)
	}
	if !reflect.DeepEqual(stderr, []string{"warning"}) {
		t.Fatalf("stderr = %v", stderr)
	}
	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read args log: %v", err)
	}
	gotArgs := strings.TrimSpace(string(rawLog))
	wantArgs := strings.Join(CreateArgs(CreateOptions{
		Template:      "empty-activity",
		Name:          "My App",
		ApplicationID: "com.example.myapp",
		Dir:           dir,
		SDKPath:       "/sdk",
	}), " ")
	if gotArgs != wantArgs {
		t.Fatalf("args = %q, want %q", gotArgs, wantArgs)
	}
}

func TestStartCreateReportsFailure(t *testing.T) {
	script, _ := fakeAndroidScript(t, `echo "template failed" >&2; exit 3`)
	session, err := StartCreate(CreateOptions{
		Path:          script,
		Dir:           t.TempDir(),
		Env:           append(os.Environ(), "LOG="+filepath.Join(t.TempDir(), "calls.log")),
		Name:          "App",
		ApplicationID: "com.example.app",
	})
	if err != nil {
		t.Fatalf("StartCreate error: %v", err)
	}
	var result runner.Result
	for event := range session.Events() {
		if event.Kind == runner.KindExited {
			result = event.Result
		}
	}
	if result.ExitCode != 3 {
		t.Fatalf("exit code = %d, want 3", result.ExitCode)
	}
}

func TestStartCreateCancel(t *testing.T) {
	script, _ := fakeAndroidScript(t, `sleep 5`)
	session, err := StartCreate(CreateOptions{
		Path:          script,
		Dir:           t.TempDir(),
		Env:           append(os.Environ(), "LOG="+filepath.Join(t.TempDir(), "calls.log")),
		Name:          "App",
		ApplicationID: "com.example.app",
	})
	if err != nil {
		t.Fatalf("StartCreate error: %v", err)
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		session.Cancel()
	}()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("create did not stop after cancel")
		case event, ok := <-session.Events():
			if !ok {
				t.Fatal("events closed without exit")
			}
			if event.Kind == runner.KindExited {
				if !event.Result.Canceled {
					t.Fatalf("result = %+v, want canceled", event.Result)
				}
				return
			}
		}
	}
}

func TestProbeCreateListsTemplates(t *testing.T) {
	probe := ProbeCreate(Env{
		Run: func(path string, args ...string) (string, error) {
			if path != "/usr/local/bin/android" {
				t.Fatalf("path = %q", path)
			}
			if want := []string{"--no-metrics", "create", "--list"}; !reflect.DeepEqual(args, want) {
				t.Fatalf("args = %v, want %v", args, want)
			}
			return sampleTemplateList, nil
		},
	}, "/usr/local/bin/android")
	if !probe.OK {
		t.Fatalf("probe = %+v, want OK", probe)
	}
	if len(probe.Templates) != 2 || !probe.Templates[0].Default {
		t.Fatalf("templates = %+v", probe.Templates)
	}
	if !strings.Contains(probe.Output, "empty-activity") {
		t.Fatalf("output = %q", probe.Output)
	}
}

func TestProbeCreateFallsBackOnUnexpectedOutput(t *testing.T) {
	probe := ProbeCreate(Env{
		Run: func(string, ...string) (string, error) { return "Welcome to Android CLI\n", nil },
	}, "/usr/local/bin/android")
	if !probe.OK {
		t.Fatalf("probe = %+v, want OK", probe)
	}
	if !reflect.DeepEqual(probe.Templates, DefaultTemplates()) {
		t.Fatalf("templates = %+v, want default fallback", probe.Templates)
	}
	if probe.Output != "Welcome to Android CLI" {
		t.Fatalf("output = %q", probe.Output)
	}
}

func TestProbeCreateReportsFailureOutputAndReason(t *testing.T) {
	probe := ProbeCreate(Env{
		Run: func(string, ...string) (string, error) {
			return "usage: android create", errors.New("unknown command create")
		},
	}, "/usr/local/bin/android")
	if probe.OK {
		t.Fatalf("probe = %+v, want failure", probe)
	}
	if !strings.Contains(probe.Output, "usage: android create") {
		t.Fatalf("output = %q", probe.Output)
	}
	if !strings.Contains(probe.Reason, "unknown command create") {
		t.Fatalf("reason = %q", probe.Reason)
	}
}

func TestProbeCreateValidatesPathAndRunner(t *testing.T) {
	if probe := ProbeCreate(Env{}, ""); probe.OK || !strings.Contains(probe.Reason, "path") {
		t.Fatalf("probe = %+v, want empty path failure", probe)
	}
	if probe := ProbeCreate(Env{}, "/bin/android"); probe.OK || !strings.Contains(probe.Reason, "runner") {
		t.Fatalf("probe = %+v, want missing runner failure", probe)
	}
}

func TestProbeCreateCapturesStdoutAndStderrFromProcess(t *testing.T) {
	script, _ := fakeAndroidScript(t, `echo "available templates:"; echo "create failed" >&2; exit 2`)
	probe := ProbeCreate(OSEnv(), script)
	if probe.OK {
		t.Fatalf("probe = %+v, want failure", probe)
	}
	if !strings.Contains(probe.Output, "available templates:") {
		t.Fatalf("output = %q, want stdout", probe.Output)
	}
	if !strings.Contains(probe.Reason, "create failed") {
		t.Fatalf("reason = %q, want stderr", probe.Reason)
	}
}

func TestCreateSpecUsesWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	spec, err := CreateSpec(CreateOptions{
		Path:          "/bin/android",
		Dir:           dir,
		Name:          "App",
		ApplicationID: "com.example.app",
	})
	if err != nil {
		t.Fatalf("CreateSpec error: %v", err)
	}
	if spec.Dir != dir {
		t.Fatalf("dir = %q, want %q", spec.Dir, dir)
	}
	if spec.Name != "Create project" {
		t.Fatalf("name = %q", spec.Name)
	}
}
