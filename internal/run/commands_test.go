package run

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"lightlaunchpad/internal/project"
)

func structSelection(module, variant string) project.Target {
	return project.Target{Module: module, Variant: variant}
}

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake tool scripts require a POSIX shell")
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListAVDsPrefersEmulatorCommand(t *testing.T) {
	dir := t.TempDir()
	emulator := writeScript(t, dir, "emulator", "#!/bin/sh\nprintf '%s\\n' EmuOne EmuTwo\n")
	avds, err := ListAVDs(emulator, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(avds) != 2 || avds[0].Name != "EmuOne" || avds[1].Name != "EmuTwo" {
		t.Fatalf("avds = %+v", avds)
	}
}

func TestListAVDsFallsBackToFiles(t *testing.T) {
	home := t.TempDir()
	avdDir := filepath.Join(home, ".android", "avd")
	if err := os.MkdirAll(filepath.Join(avdDir, "Pixel_9.avd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(avdDir, "Pixel_8.ini"), []byte("path=Pixel_8.avd\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	avds, err := ListAVDs("", home, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(avds) != 2 || avds[0].Name != "Pixel_8" || avds[1].Name != "Pixel_9" {
		t.Fatalf("avds = %+v", avds)
	}
}

func TestApplicationIDSelectsMatchingVariant(t *testing.T) {
	dir := t.TempDir()
	writeMetadata(t, dir, "app", "freeDebug", "com.example.free")
	writeMetadata(t, dir, "app", "paidDebug", "com.example.paid")

	got, err := ApplicationID(dir, project.Target{Module: ":app", Variant: "paidDebug"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "com.example.paid" {
		t.Fatalf("applicationId = %q", got)
	}
}

func TestApplicationIDModulePathAndSingleFallback(t *testing.T) {
	dir := t.TempDir()
	writeMetadata(t, dir, "mobile/client", "debug", "com.example.client")

	got, err := ApplicationID(dir, project.Target{Module: ":mobile:client", Variant: "debug"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "com.example.client" {
		t.Fatalf("applicationId = %q", got)
	}
}

func TestApplicationIDMissing(t *testing.T) {
	_, err := ApplicationID(t.TempDir(), project.Target{Module: ":app", Variant: "debug"})
	if err == nil || !strings.Contains(err.Error(), "output-metadata.json") {
		t.Fatalf("error = %v", err)
	}
}

func writeMetadata(t *testing.T, root, moduleDir, variant, appID string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(moduleDir), "build", "outputs", "apk", variant)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"applicationId":%q,"variantName":%q}`, appID, variant)
	if err := os.WriteFile(filepath.Join(dir, "output-metadata.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestResolveAndStartActivityWithFakeAdb(t *testing.T) {
	dir := t.TempDir()
	adb := writeScript(t, dir, "adb", `#!/bin/sh
if [ "$1" = "-s" ] && [ "$4" = "cmd" ]; then
  echo "priority=0 ..."
  echo "com.example/.MainActivity"
  exit 0
fi
if [ "$1" = "-s" ] && [ "$4" = "am" ]; then
  echo "Starting: Intent { cmp=com.example/.MainActivity }"
  exit 0
fi
exit 1
`)
	component, err := ResolveActivity(adb, "emulator-5554", "com.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	if component != "com.example/.MainActivity" {
		t.Fatalf("component = %q", component)
	}
	out, err := StartActivity(adb, "emulator-5554", component, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Starting: Intent") {
		t.Fatalf("output = %q", out)
	}
}
