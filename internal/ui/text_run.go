package ui

import (
	"strings"
	"time"
)

const (
	runStagePreparing = "Preparing"
	runStageRunning   = "Running"
	runStageStopping  = "Stopping"

	runCanceledSummary = "Canceled"
	runStoppedSummary  = "Stopped"

	reasonNoDeviceOrAVDAvailable = "No device or AVD available"
	reasonNoDeviceOrAVDSelected  = "No device or AVD selected"
	reasonDeviceUnauthorized     = "Device unauthorized · accept the debugging prompt"
	reasonDeviceOffline          = "Device offline"
	reasonNoDesktopTarget        = "No desktop target"
	reasonEmulatorMissing        = "emulator: Install emulator"
	reasonDesktopAlreadyRunning  = "Desktop app is already running"

	fixStopDesktopRun = "Press [Esc] to stop the running app before starting another session"

	outputDesktopAlreadyRunning = "Desktop app is already running · [Esc] to stop"

	errDesktopClosedUnexpectedly    = "desktop app closed unexpectedly"
	errDesktopFinishedWithoutResult = "desktop app finished without result"
	errRunClosedUnexpectedly        = "run closed unexpectedly"
	errRunFinishedWithoutResult     = "run finished without result"

	deviceSelectionUnavailableTitle = "Device selection unavailable"
	deviceDrawerTitle               = "Devices"
	noDevicesOrAVDs                 = "No devices or AVDs"
	connectDeviceHint               = "Connect a device or start an emulator, then press [R] to refresh"
	deviceSelectedSuffix            = " · selected"
	deviceNoticeUnauthorized        = "Unauthorized — accept the USB debugging prompt on the device"
	deviceNoticeOffline             = "Offline — restart the emulator, then press [R] to refresh"
	deviceNoticeNoReady             = "No ready device — start an AVD or connect a device"
)

func runItemDisplayLabel(name string) string {
	return name + " (AVD)"
}

func runAVDStoppedHint(name string) string {
	return runItemDisplayLabel(name) + " · stopped · [Enter] starts it"
}

func deviceCannotLaunchNotice(state string) string {
	return "Device " + state + " — cannot launch"
}

func deviceStateReason(state string) string {
	return "Device " + state
}

func runSuccessSummary(d time.Duration) string {
	return "Launched · " + shortDuration(d)
}

func desktopExitedSummary(d time.Duration) string {
	return "Exited · " + shortDuration(d)
}

func (m Model) runItemLabel(item runItem) string {
	if item.kind == runItemAVD {
		return runItemDisplayLabel(item.avd)
	}
	name := item.serial
	if item.avd != "" {
		name = item.avd
	}
	switch item.state {
	case "device":
		if item.avd != "" || strings.HasPrefix(item.serial, "emulator-") {
			return name + " (emulator)"
		}
		return name + " (ready)"
	case "unauthorized":
		return name + " (unauthorized) · accept the debugging prompt"
	case "offline":
		return name + " (offline)"
	default:
		return name + " (" + item.state + ")"
	}
}
