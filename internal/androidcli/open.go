package androidcli

import "fmt"

func OpenCommand(goos, path string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{path}
	case "windows":
		return "explorer", []string{path}
	default:
		return "xdg-open", []string{path}
	}
}

func OpenFile(goos, path string) error {
	name, args := OpenCommand(goos, path)
	if err := startDetached(name, args); err != nil {
		return fmt.Errorf("open path: %w", err)
	}
	return nil
}
