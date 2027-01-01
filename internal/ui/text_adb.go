package ui

const (
	actionADBToolsName      = "ADB tools"
	actionADBToolsSubtitle  = "device screenshots"
	hintADBTools            = "ADB tools"
	adbPageTitle            = "ADB tools"
	tileStatusAdbNotChecked = "○ not checked"
	tileStatusAdbFound      = "✓ found"
	tileStatusAdbMissing    = "✗ not found"

	adbStatusTitle          = adbPageTitle
	adbStatusChecking       = "Checking adb…"
	adbStatusFound          = "✓ adb found"
	adbStatusMissing        = "✗ adb not found"
	adbToolsTitle           = "Tools"
	adbScreenshotsName      = "Screenshots"
	adbScreenshotsSubtitle  = "device & emulator"
	adbScreenshotsDisabled  = "disabled"
	adbReasonChecking       = "Waiting for the adb check"
	adbReasonMissing        = "adb is not installed"
	adbReasonFoundUnchecked = "adb has not been checked yet"
	adbInstallLabel         = "Install: "
	adbDocsLabel            = "Docs: "
	adbMissingExplanation   = "adb is required for device screenshots."
	adbRecheckHint          = "After installing, press [R] to recheck."
	adbMultipleDeviceHint   = "Several ready devices found · choose one in the dashboard device list, then press [R] to refresh."
	adbNoReadyDeviceHint    = "No ready device · connect a device or start an AVD from Run, then press [R] to refresh."
	adbNoDeviceHint         = "No devices or AVDs found · press [R] to refresh."
	hintCapture             = "capture"
	hintOpenFolder          = "open folder"

	adbCaptureTaskName      = "Capture screenshot"
	adbCapturingStatus      = "Capturing screenshot…"
	adbCaptureCanceled      = "Capture canceled"
	adbCaptureFailedPrefix  = "Capture failed · "
	adbCaptureClosedMessage = "Screenshot capture ended unexpectedly"
	adbCaptureEmptyPath     = "no screenshot file was created"
	adbSavedPrefix          = "Screenshot saved · "
	adbSavedOutputPrefix    = "Saved: "
	adbOpenMissing          = "No screenshots yet · press [Enter] to capture"
	adbFolderOpened         = "Folder opened"
	adbOpeningFolder        = "Opening folder…"
	adbOpenFailedPrefix     = "Could not open folder: "
)

func adbSavedStatus(fileName string) string {
	return adbSavedPrefix + fileName
}

func adbFoundLine(version, path string) string {
	line := adbStatusFound
	if version != "" {
		line += " · " + version
	}
	if path != "" {
		line += " · " + path
	}
	return line
}
