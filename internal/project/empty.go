package project

import "os"

var ignoredEmptyEntries = map[string]bool{
	".git":      true,
	".DS_Store": true,
}

func IsEmptyDir(dir string) bool {
	return IsEmptyDirWith(dir, os.ReadDir)
}

func IsEmptyDirWith(dir string, readDir func(string) ([]os.DirEntry, error)) bool {
	if dir == "" {
		return false
	}
	entries, err := readDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !ignoredEmptyEntries[entry.Name()] {
			return false
		}
	}
	return true
}
