package androidcli

import "lightlaunchpad/internal/platform"

func OpenCommand(goos, path string) (string, []string) {
	return platform.OpenCommand(goos, path)
}

func OpenFile(goos, path string) error {
	return platform.OpenFile(goos, path)
}
