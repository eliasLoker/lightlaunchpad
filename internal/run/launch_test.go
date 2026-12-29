package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lightlaunchpad/internal/project"
)

func runToFinish(t *testing.T, r *Run, timeout time.Duration) ([]string, Result) {
	t.Helper()
	var lines []string
	deadline := time.After(timeout)
	events := eventStream(r)
	for {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("events closed without result")
			}
			switch event.Kind {
			case EventOutput:
				lines = append(lines, event.Line)
			case EventStage:
			case EventFinished:
				if event.Result == nil {
					t.Fatal("finished event without result")
				}
				return lines, *event.Result
			}
		case <-deadline:
			t.Fatal("timed out waiting for run result")
		}
	}
}

func eventStream(r *Run) <-chan Event {
	out := make(chan Event)
	go func() {
		defer close(out)
		for {
			event, ok := r.Next()
			if !ok {
				return
			}
			out <- event
		}
	}()
	return out
}

func fakeProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeMetadata(t, dir, "app", "debug", "com.example")
	return dir
}

func TestStartValidatesOptions(t *testing.T) {
	valid := Options{
		Dir:         t.TempDir(),
		GradlewPath: "/bin/sh",
		AdbPath:     "/bin/sh",
		Target:      project.Target{Module: ":app", Variant: "debug"},
		Device:      Device{Serial: "emulator-5554", State: "device"},
	}
	tests := []struct {
		name   string
		mutate func(*Options)
		want   string
	}{
		{"dir", func(o *Options) { o.Dir = "" }, "project directory is empty"},
		{"gradlew", func(o *Options) { o.GradlewPath = "" }, "gradlew path is empty"},
		{"adb", func(o *Options) { o.AdbPath = "" }, "adb path is empty"},
		{"module", func(o *Options) { o.Target.Module = "" }, "module is empty"},
		{"variant", func(o *Options) { o.Target.Variant = "" }, "variant is empty"},
		{"device", func(o *Options) { o.Device = Device{} }, "device serial is empty"},
		{"avd emulator", func(o *Options) { o.StartAVD = "Pixel"; o.EmulatorPath = "" }, "emulator path is empty"},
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

func TestRunInstallsAndLaunchesOnDevice(t *testing.T) {
	dir := fakeProject(t)
	bin := t.TempDir()
	gradleLog := filepath.Join(bin, "gradle.log")
	adbLog := filepath.Join(bin, "adb.log")
	gradlew := writeScript(t, bin, "gradlew", "#!/bin/sh\necho \"$@\" >> "+gradleLog+"\necho 'Installing app'\nexit 0\n")
	adb := writeScript(t, bin, "adb", `#!/bin/sh
echo "$@" >> `+adbLog+`
case "$1" in
  devices)
    printf 'List of devices attached\nemulator-5554\tdevice\n'
    ;;
  -s)
    case "$3" in
      emu)
        printf 'Pixel_8_API_34\nOK\n'
        ;;
      shell)
        if [ "$4" = "cmd" ]; then
          echo "com.example/.MainActivity"
        else
          echo "Starting: Intent { cmp=com.example/.MainActivity }"
        fi
        ;;
    esac
    ;;
esac
exit 0
`)
	run, err := Start(Options{
		Dir:         dir,
		GradlewPath: gradlew,
		AdbPath:     adb,
		Target:      project.Target{Module: ":app", Variant: "debug"},
		Device:      Device{Serial: "emulator-5554", State: "device"},
	})
	if err != nil {
		t.Fatal(err)
	}
	lines, result := runToFinish(t, run, 10*time.Second)
	if result.Err != nil || result.Canceled || result.ExitCode != 0 {
		t.Fatalf("result = %+v", result)
	}
	joined := strings.Join(lines, "\n")
	for _, want := range []string{
		"$ ./gradlew :app:installDebug --console=plain",
		"Installing app",
		"$ adb -s emulator-5554 shell cmd package resolve-activity --brief",
		"android.intent.category.LAUNCHER com.example",
		"$ adb -s emulator-5554 shell am start -n com.example/.MainActivity",
		"Starting: Intent",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("output missing %q:\n%s", want, joined)
		}
	}
	var resolved bool
	for _, line := range lines {
		if line == "com.example/.MainActivity" {
			resolved = true
		}
	}
	if !resolved {
		t.Errorf("resolve-activity output missing from log:\n%s", joined)
	}
	gradleArgs, _ := os.ReadFile(gradleLog)
	if strings.TrimSpace(string(gradleArgs)) != ":app:installDebug --console=plain" {
		t.Errorf("gradle args = %q", gradleArgs)
	}
	adbInv := string(mustRead(t, adbLog))
	if !strings.Contains(adbInv, "-s emulator-5554 shell am start -n com.example/.MainActivity") {
		t.Errorf("adb invocations = %q", adbInv)
	}
}

func TestRunFailsWhenDeviceVanishes(t *testing.T) {
	dir := fakeProject(t)
	bin := t.TempDir()
	gradleLog := filepath.Join(bin, "gradle.log")
	gradlew := writeScript(t, bin, "gradlew", "#!/bin/sh\necho \"$@\" >> "+gradleLog+"\nexit 0\n")
	adb := writeScript(t, bin, "adb", "#!/bin/sh\nprintf 'List of devices attached\\n'\n")
	run, err := Start(Options{
		Dir:         dir,
		GradlewPath: gradlew,
		AdbPath:     adb,
		Target:      project.Target{Module: ":app", Variant: "debug"},
		Device:      Device{Serial: "emulator-5554", State: "device"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, result := runToFinish(t, run, 10*time.Second)
	if result.Err == nil || !strings.Contains(result.Reason, "no longer connected") {
		t.Fatalf("result = %+v", result)
	}
	if _, err := os.Stat(gradleLog); !os.IsNotExist(err) {
		t.Errorf("gradle should not run when the device vanished, stat err = %v", err)
	}
}

func TestRunGradleFailureUsesWhatWentWrong(t *testing.T) {
	dir := fakeProject(t)
	bin := t.TempDir()
	gradlew := writeScript(t, bin, "gradlew", `#!/bin/sh
echo "FAILURE: Build failed with an exception."
echo "* What went wrong:"
echo "Installation failed"
echo "* Try:"
exit 1
`)
	adb := writeScript(t, bin, "adb", "#!/bin/sh\nprintf 'List of devices attached\\nemulator-5554\\tdevice\\n'\n")
	run, err := Start(Options{
		Dir:         dir,
		GradlewPath: gradlew,
		AdbPath:     adb,
		Target:      project.Target{Module: ":app", Variant: "debug"},
		Device:      Device{Serial: "emulator-5554", State: "device"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, result := runToFinish(t, run, 10*time.Second)
	if result.ExitCode != 1 || result.Reason != "Installation failed" {
		t.Fatalf("result = %+v", result)
	}
}

func TestRunStartsAVDWaitsForBootAndLaunches(t *testing.T) {
	dir := fakeProject(t)
	bin := t.TempDir()
	gradlew := writeScript(t, bin, "gradlew", "#!/bin/sh\nexit 0\n")
	emulator := writeScript(t, bin, "emulator", "#!/bin/sh\necho 'emulator stdout line'\necho 'emulator stderr line' >&2\nsleep 0.5\n")
	adb := writeScript(t, bin, "adb", `#!/bin/sh
case "$1" in
  devices)
    printf 'List of devices attached\nemulator-5554\tdevice\n'
    ;;
  -s)
    case "$3" in
      emu)
        printf 'Pixel_8_API_34\nOK\n'
        ;;
      shell)
        case "$4" in
          getprop)
            sleep 0.1
            echo 1
            ;;
          cmd)
            echo "com.example/.MainActivity"
            ;;
          am)
            echo "Starting: Intent"
            ;;
        esac
        ;;
    esac
    ;;
esac
exit 0
`)
	run, err := Start(Options{
		Dir:          dir,
		GradlewPath:  gradlew,
		AdbPath:      adb,
		EmulatorPath: emulator,
		Target:       project.Target{Module: ":app", Variant: "debug"},
		StartAVD:     "Pixel_8_API_34",
		PollInterval: 10 * time.Millisecond,
		BootTimeout:  2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	lines, result := runToFinish(t, run, 10*time.Second)
	if result.Err != nil || result.Canceled || result.ExitCode != 0 {
		t.Fatalf("result = %+v", result)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "$ emulator -avd Pixel_8_API_34") ||
		!strings.Contains(joined, "emulator stdout line") ||
		!strings.Contains(joined, "emulator stderr line") ||
		!strings.Contains(joined, "installDebug") ||
		!strings.Contains(joined, "am start -n com.example/.MainActivity") {
		t.Errorf("output = %s", joined)
	}
}

func TestRunCancelKillsInstall(t *testing.T) {
	dir := fakeProject(t)
	bin := t.TempDir()
	gradlew := writeScript(t, bin, "gradlew", "#!/bin/sh\nsleep 5\n")
	adb := writeScript(t, bin, "adb", "#!/bin/sh\nprintf 'List of devices attached\\nemulator-5554\\tdevice\\n'\n")
	run, err := Start(Options{
		Dir:         dir,
		GradlewPath: gradlew,
		AdbPath:     adb,
		Target:      project.Target{Module: ":app", Variant: "debug"},
		Device:      Device{Serial: "emulator-5554", State: "device"},
	})
	if err != nil {
		t.Fatal(err)
	}
	events := eventStream(run)
	deadline := time.After(10 * time.Second)
	sawInstalling := false
	for {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("events closed before cancellation result")
			}
			if event.Kind == EventStage && event.Stage == StageInstalling {
				sawInstalling = true
				run.Cancel()
			}
			if event.Kind == EventFinished {
				if !sawInstalling {
					t.Fatal("never reached install stage")
				}
				if event.Result == nil || !event.Result.Canceled {
					t.Fatalf("result = %+v", event.Result)
				}
				return
			}
		case <-deadline:
			t.Fatal("timed out waiting for cancellation")
		}
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
