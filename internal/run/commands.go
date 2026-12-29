package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"lightlaunchpad/internal/project"
)

func ListDevices(adbPath string, env []string) ([]Device, error) {
	if adbPath == "" {
		return nil, errors.New("list devices: adb path is empty")
	}
	out, err := runOutput("adb", adbPath, []string{"devices"}, "", env)
	if err != nil {
		return nil, err
	}
	return ParseDevices(out), nil
}

func AvdName(adbPath, serial string, env []string) (string, error) {
	if adbPath == "" {
		return "", errors.New("query AVD name: adb path is empty")
	}
	out, err := runOutput("adb", adbPath, []string{"-s", serial, "emu", "avd", "name"}, "", env)
	if err != nil {
		return "", err
	}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || line == "OK" {
			continue
		}
		return line, nil
	}
	return "", fmt.Errorf("query AVD name for %s: empty response", serial)
}

func ListAVDs(emulatorPath, home string, env []string) ([]AVD, error) {
	var cmdErr error
	if emulatorPath != "" {
		out, err := runOutput("emulator", emulatorPath, []string{"-list-avds"}, "", env)
		if err == nil {
			if avds := ParseAVDs(out); len(avds) > 0 {
				return avds, nil
			}
		} else {
			cmdErr = err
		}
	}
	avds, err := scanAVDs(home, env)
	if err != nil {
		if cmdErr != nil {
			return nil, cmdErr
		}
		return nil, err
	}
	if len(avds) > 0 || cmdErr == nil {
		return avds, nil
	}
	return nil, cmdErr
}

func scanAVDs(home string, env []string) ([]AVD, error) {
	var dirs []string
	if dir := strings.TrimSpace(envValue(env, "ANDROID_AVD_HOME")); dir != "" {
		dirs = append(dirs, dir)
	}
	if userHome := strings.TrimSpace(envValue(env, "ANDROID_USER_HOME")); userHome != "" {
		dirs = append(dirs, filepath.Join(userHome, "avd"))
	}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, ".android", "avd"))
	}

	seen := map[string]bool{}
	var names []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("read AVD directory %s: %w", dir, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			switch {
			case strings.HasSuffix(name, ".ini"):
				name = strings.TrimSuffix(name, ".ini")
			case entry.IsDir() && strings.HasSuffix(name, ".avd"):
				name = strings.TrimSuffix(name, ".avd")
			default:
				continue
			}
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	avds := make([]AVD, len(names))
	for i, name := range names {
		avds[i] = AVD{Name: name}
	}
	return avds, nil
}

func ResolveActivity(adbPath, serial, appID string, env []string) (string, error) {
	if adbPath == "" {
		return "", errors.New("resolve activity: adb path is empty")
	}
	out, err := runOutput("adb", adbPath, []string{
		"-s", serial, "shell", "cmd", "package", "resolve-activity", "--brief",
		"-a", "android.intent.action.MAIN",
		"-c", "android.intent.category.LAUNCHER",
		appID,
	}, "", env)
	if err != nil {
		return "", err
	}
	var component string
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if strings.Contains(line, "/") && !strings.ContainsAny(line, " \t") {
			component = line
		}
	}
	if component == "" {
		return "", fmt.Errorf("resolve activity for %s: no launchable activity in response %q", appID, strings.TrimSpace(out))
	}
	return component, nil
}

func StartActivity(adbPath, serial, component string, env []string) (string, error) {
	if adbPath == "" {
		return "", errors.New("start activity: adb path is empty")
	}
	out, err := runOutput("adb", adbPath, []string{
		"-s", serial, "shell", "am", "start", "-n", component,
	}, "", env)
	if err != nil {
		return out, err
	}
	trimmed := strings.TrimSpace(out)
	if strings.HasPrefix(trimmed, "Error") || strings.Contains(trimmed, "Error:") {
		return out, fmt.Errorf("start activity %s: %s", component, trimmed)
	}
	return out, nil
}

func InstallTask(target project.Selection) string {
	variant := project.Variant{Name: target.Variant}.Title()
	return target.Module + ":install" + variant
}

func InstallArgs(target project.Selection) []string {
	return []string{InstallTask(target), "--console=plain"}
}

func InstallCommandLine(target project.Selection) string {
	return "./gradlew " + strings.Join(InstallArgs(target), " ")
}

func ModuleDir(dir, modulePath string) string {
	path := strings.TrimPrefix(modulePath, ":")
	if path == "" {
		return dir
	}
	return filepath.Join(dir, filepath.FromSlash(strings.ReplaceAll(path, ":", "/")))
}

type outputMetadata struct {
	ApplicationID string `json:"applicationId"`
	VariantName   string `json:"variantName"`
}

func ApplicationID(dir string, target project.Selection) (string, error) {
	moduleDir := ModuleDir(dir, target.Module)
	apkDir := filepath.Join(moduleDir, "build", "outputs", "apk")

	type candidate struct {
		path          string
		applicationID string
		variantName   string
	}
	var candidates []candidate
	err := filepath.WalkDir(apkDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, fs.ErrNotExist) {
				return nil
			}
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "output-metadata.json" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var metadata outputMetadata
		if err := json.Unmarshal(data, &metadata); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		if strings.TrimSpace(metadata.ApplicationID) == "" {
			return nil
		}
		candidates = append(candidates, candidate{
			path:          path,
			applicationID: strings.TrimSpace(metadata.ApplicationID),
			variantName:   strings.TrimSpace(metadata.VariantName),
		})
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("find applicationId for %s: %w", target.Module, err)
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].path < candidates[j].path
	})
	if len(candidates) == 0 {
		return "", fmt.Errorf("find applicationId for %s: no output-metadata.json under %s", target.Module, apkDir)
	}

	var exact, pathMatch []candidate
	normalizedVariant := normalizeMatch(target.Variant)
	for _, c := range candidates {
		if strings.EqualFold(c.variantName, target.Variant) {
			exact = append(exact, c)
			continue
		}
		if normalizedVariant != "" && strings.Contains(normalizeMatch(c.path), normalizedVariant) {
			pathMatch = append(pathMatch, c)
		}
	}
	if len(exact) > 0 {
		return exact[0].applicationID, nil
	}
	if len(pathMatch) > 0 {
		return pathMatch[0].applicationID, nil
	}
	if len(candidates) == 1 {
		return candidates[0].applicationID, nil
	}
	return "", fmt.Errorf("find applicationId for %s: %d output-metadata.json files but none match variant %q", target.Module, len(candidates), target.Variant)
}

func normalizeMatch(value string) string {
	replacer := strings.NewReplacer("/", "", "\\", "", "_", "", "-", "")
	return strings.ToLower(replacer.Replace(value))
}

func runOutput(name, path string, args []string, dir string, env []string) (string, error) {
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			return "", fmt.Errorf("%s: %w: %s", name, err, detail)
		}
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return string(out), nil
}

func envValue(env []string, key string) string {
	if env == nil {
		return os.Getenv(key)
	}
	prefix := key + "="
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			return strings.TrimPrefix(kv, prefix)
		}
	}
	return ""
}
