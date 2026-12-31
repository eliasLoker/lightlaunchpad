package project

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIsEmptyDir(t *testing.T) {
	tests := []struct {
		name  string
		dirs  []string
		files []string
		want  bool
	}{
		{name: "empty", want: true},
		{name: "git dir", dirs: []string{".git"}, want: true},
		{name: "git file", files: []string{".git"}, want: true},
		{name: "ds store", files: []string{".DS_Store"}, want: true},
		{name: "git and ds store", dirs: []string{".git"}, files: []string{".DS_Store"}, want: true},
		{name: "other file", files: []string{"README.md"}, want: false},
		{name: "other dir", dirs: []string{"src"}, want: false},
		{name: "other hidden file", files: []string{".gitignore"}, want: false},
		{name: "settings file", files: []string{"settings.gradle.kts"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, d := range tt.dirs {
				if err := os.Mkdir(filepath.Join(dir, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for _, f := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, f), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := IsEmptyDir(dir); got != tt.want {
				t.Errorf("IsEmptyDir() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsEmptyDirMissingDir(t *testing.T) {
	if IsEmptyDir(filepath.Join(t.TempDir(), "missing")) {
		t.Error("missing directory should not be treated as empty")
	}
}

func TestIsEmptyDirEmptyPath(t *testing.T) {
	if IsEmptyDir("") {
		t.Error("empty path should not be treated as empty")
	}
}

func TestIsEmptyDirReadError(t *testing.T) {
	got := IsEmptyDirWith("/broken", func(string) ([]os.DirEntry, error) {
		return nil, errors.New("permission denied")
	})
	if got {
		t.Error("unreadable directory should not be treated as empty")
	}
}
