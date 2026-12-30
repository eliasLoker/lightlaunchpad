package androidcli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func CacheRoot(userCacheDir, tempDir string) string {
	base := userCacheDir
	if base == "" {
		base = tempDir
	}
	return filepath.Join(base, "lightlaunchpad", "previews")
}

func projectFolder(projectDir string) string {
	clean := filepath.Clean(projectDir)
	sum := sha256.Sum256([]byte(clean))
	base := SafeName(filepath.Base(clean))
	return base + "-" + hex.EncodeToString(sum[:])[:8]
}

func moduleFolder(module, variant string) string {
	name := strings.TrimPrefix(strings.TrimSpace(module), ":")
	name = strings.ReplaceAll(name, ":", "-")
	folder := SafeName(name)
	if variant != "" {
		folder += "-" + SafeName(variant)
	}
	return folder
}

func fileFolder(relFile string) string {
	base := filepath.Base(strings.TrimSpace(relFile))
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "preview.kt"
	}
	return SafeName(base)
}

func PreviewDir(root, projectDir, module, variant, relFile string) string {
	return filepath.Join(root, projectFolder(projectDir), moduleFolder(module, variant), fileFolder(relFile))
}

func SafePreviewDir(userCacheDir, tempDir, projectDir, module, variant, relFile string) string {
	dir := PreviewDir(CacheRoot(userCacheDir, tempDir), projectDir, module, variant, relFile)
	if !pathWithin(projectDir, dir) {
		return dir
	}
	return PreviewDir(CacheRoot("", tempDir), projectDir, module, variant, relFile)
}

func pathWithin(root, path string) bool {
	if strings.TrimSpace(root) == "" {
		return false
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(rootAbs, pathAbs)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func PreviewName(fqn string) string {
	name := strings.TrimSpace(fqn)
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	return name
}

func SafeName(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "._")
	if name == "" {
		return "preview"
	}
	return name
}

func PreviewBaseName(fqn string) string {
	return SafeName(PreviewName(fqn)) + ".png"
}

func OutputBase(dir, fqn string) string {
	return filepath.Join(dir, PreviewBaseName(fqn))
}

func PreviewImages(dir, fqn string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	base := PreviewBaseName(fqn)
	stem := strings.TrimSuffix(base, ".png")
	var out []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name == base || isConfigurationImage(name, stem) {
			out = append(out, filepath.Join(dir, name))
		}
	}
	sort.Strings(out)
	return out
}

func isConfigurationImage(name, stem string) bool {
	ext := filepath.Ext(name)
	if !strings.EqualFold(ext, ".png") {
		return false
	}
	prefix := stem + "_"
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	suffix := name[len(prefix) : len(name)-len(ext)]
	if suffix == "" {
		return false
	}
	for _, r := range suffix {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func PrunePreviewImages(dir, fqn string, keep []string) error {
	keepSet := make(map[string]bool, len(keep))
	for _, path := range keep {
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		keepSet[abs] = true
	}
	for _, path := range PreviewImages(dir, fqn) {
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		if keepSet[abs] {
			continue
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

func Images(dir string) []string {
	if _, err := os.Stat(dir); err != nil {
		return nil
	}
	var out []string
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
			return nil
		}
		out = append(out, path)
		return nil
	})
	sort.Strings(out)
	return out
}
