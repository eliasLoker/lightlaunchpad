package project

import (
	"os"
	"path/filepath"
)

var settingsFiles = []string{"settings.gradle.kts", "settings.gradle"}

func SettingsFile(dir string) (string, bool) {
	return SettingsFileWith(dir, os.Stat)
}

func SettingsFileWith(dir string, stat func(string) (os.FileInfo, error)) (string, bool) {
	if dir == "" {
		return "", false
	}
	for _, name := range settingsFiles {
		info, err := stat(filepath.Join(dir, name))
		if err == nil && !info.IsDir() {
			return name, true
		}
	}
	return "", false
}
