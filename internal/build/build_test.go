package build

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/project"
	"lightlaunchpad/internal/runner"
)

func TestArgsForDefaultTarget(t *testing.T) {
	args := Args(project.Target{Module: ":app", Variant: "debug"})
	want := []string{":app:assembleDebug", "--console=plain"}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Fatalf("args = %q, want %q", args, want)
	}
}

func TestArgsForNamedModuleAndFlavor(t *testing.T) {
	target := project.Target{Module: ":mobile:client", Variant: "freeDebug"}
	if got := Task(target); got != ":mobile:client:assembleFreeDebug" {
		t.Errorf("task = %q", got)
	}
	if got := CommandLine(target); got != "./gradlew :mobile:client:assembleFreeDebug --console=plain" {
		t.Errorf("command line = %q", got)
	}
}

func TestTaskKeepsUppercaseVariant(t *testing.T) {
	if got := Task(project.Target{Module: ":app", Variant: "Release"}); got != ":app:assembleRelease" {
		t.Errorf("task = %q", got)
	}
}

func TestStartValidatesOptions(t *testing.T) {
	valid := Options{
		Dir:         t.TempDir(),
		GradlewPath: "/bin/sh",
		Target:      project.Target{Module: ":app", Variant: "debug"},
	}
	tests := []struct {
		name   string
		mutate func(*Options)
		want   string
	}{
		{"dir", func(o *Options) { o.Dir = "" }, "project directory is empty"},
		{"gradlew", func(o *Options) { o.GradlewPath = "" }, "gradlew path is empty"},
		{"module", func(o *Options) { o.Target.Module = "" }, "module is empty"},
		{"variant", func(o *Options) { o.Target.Variant = "" }, "variant is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := valid
			tt.mutate(&options)
			_, err := Start(options)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Start() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestStartRunsAssembleTask(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake Gradle wrapper requires a POSIX shell")
	}
	script := filepath.Join(t.TempDir(), "gradlew")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\"\nexit 0\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	run, err := Start(Options{
		Dir:         t.TempDir(),
		GradlewPath: script,
		Target:      project.Target{Module: ":app", Variant: "freeDebug"},
	})
	if err != nil {
		t.Fatal(err)
	}

	events := eventChannel(run)
	var lines []string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("event stream closed before exit")
			}
			if event.Kind == runner.KindLine {
				lines = append(lines, event.Line)
				continue
			}
			if event.Result.ExitCode != 0 || event.Result.Err != nil || event.Result.Canceled {
				t.Fatalf("result = %+v", event.Result)
			}
			want := ":app:assembleFreeDebug|--console=plain"
			if got := strings.Join(lines, "|"); got != want {
				t.Fatalf("output = %q, want %q", got, want)
			}
			return
		case <-timeout:
			t.Fatal("timed out waiting for build process")
		}
	}
}

func eventChannel(run *Run) <-chan runner.Event {
	out := make(chan runner.Event)
	go func() {
		defer close(out)
		for {
			event, ok := run.Next()
			if !ok {
				return
			}
			out <- event
		}
	}()
	return out
}

func TestDesktopBuildTask(t *testing.T) {
	target := project.Target{Module: ":desktop", Platform: project.PlatformDesktop}
	if got := Task(target); got != ":desktop:llpDesktopBuild" {
		t.Errorf("task = %q", got)
	}
	if got := Args(target); strings.Join(got, "|") != ":desktop:llpDesktopBuild|--console=plain" {
		t.Errorf("args = %q", got)
	}
}
