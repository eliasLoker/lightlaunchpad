package platform

import (
	"path/filepath"
	"strings"
)

func CacheRoot(userCacheDir, tempDir, area string) string {
	base := userCacheDir
	if strings.TrimSpace(base) == "" {
		base = tempDir
	}
	return filepath.Join(base, "lightlaunchpad", area)
}
