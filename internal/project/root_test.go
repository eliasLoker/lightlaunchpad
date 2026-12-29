package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsFile(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  string
		ok    bool
	}{
		{name: "empty", want: "", ok: false},
		{name: "kts", files: []string{"settings.gradle.kts"}, want: "settings.gradle.kts", ok: true},
		{name: "groovy", files: []string{"settings.gradle"}, want: "settings.gradle", ok: true},
		{name: "kts wins", files: []string{"settings.gradle", "settings.gradle.kts"}, want: "settings.gradle.kts", ok: true},
		{name: "unrelated", files: []string{"build.gradle.kts"}, want: "", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, ok := SettingsFile(dir)
			if got != tt.want || ok != tt.ok {
				t.Errorf("SettingsFile() = %q, %v; want %q, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestSettingsFileIgnoresDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "settings.gradle"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := SettingsFile(dir); ok {
		t.Error("directory named settings.gradle should not count")
	}
}
