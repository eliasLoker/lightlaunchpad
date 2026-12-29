package version

import "runtime/debug"

var (
	VersionName = ""
	VersionCode = ""
)

func Name() string {
	if VersionName != "" {
		return VersionName
	}
	return devName()
}

func Label() string {
	if VersionName == "" {
		return devName()
	}
	if VersionCode != "" {
		return "v" + VersionName + " (" + VersionCode + ")"
	}
	return "v" + VersionName
}

func IsRelease() bool {
	return VersionName != ""
}

func devName() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	var revision string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}
	if revision == "" {
		return "dev"
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}
	if modified {
		revision += "-dirty"
	}
	return "dev (" + revision + ")"
}
