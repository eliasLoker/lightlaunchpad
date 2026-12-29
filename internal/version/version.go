// Package version is the single source of truth for the application version,
// using Android-style naming: a user-visible version name and a build code.
package version

import "fmt"

const (
	// VersionName is the user-visible version, following semantic versioning.
	VersionName = "0.1.0"
	// VersionCode is a monotonically increasing build number, bumped on every release.
	VersionCode = 1
)

// String returns the version in the form "0.1.0 (1)".
func String() string {
	return fmt.Sprintf("%s (%d)", VersionName, VersionCode)
}
