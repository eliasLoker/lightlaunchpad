package version

import "fmt"

const (
	VersionName = "0.1.0"
	VersionCode = 1
)

func String() string {
	return fmt.Sprintf("%s (%d)", VersionName, VersionCode)
}
