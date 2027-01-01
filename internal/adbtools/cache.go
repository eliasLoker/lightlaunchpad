package adbtools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lightlaunchpad/internal/platform"
)

func CacheRoot(userCacheDir, tempDir string) string {
	return platform.CacheRoot(userCacheDir, tempDir, "screenshots")
}

func DeviceDir(root, serial string) string {
	return filepath.Join(root, SanitizeSerial(serial))
}

func SanitizeSerial(serial string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(serial) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "._")
	if name == "" {
		return "device"
	}
	return name
}

func Timestamp(now time.Time) string {
	return now.Format("20060102-150405")
}

func UniquePath(dir string, now time.Time) string {
	base := Timestamp(now)
	path := filepath.Join(dir, base+".png")
	for suffix := 1; ; suffix++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path
		}
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.png", base, suffix))
	}
}

func ScreenshotFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !strings.EqualFold(filepath.Ext(name), ".png") {
			continue
		}
		files = append(files, name)
	}
	return files
}
