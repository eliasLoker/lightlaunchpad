package ui

const (
	actionStopDaemonName     = "Stop Gradle daemon"
	actionStopDaemonLabel    = "Stop daemon"
	actionStopDaemonShort    = "STOP DAEMON"
	actionSubtitleStopDaemon = "stop gradle daemons"
	daemonCommandLine        = "$ ./gradlew --stop"

	actionGroupTargetLabel      = "TARGET"
	actionGroupProjectLabel     = "PROJECT"
	actionGroupMaintenanceLabel = "MAINTENANCE"

	hintDaemon             = "daemon"
	hintConfirm            = "confirm"
	hintConfirmationCancel = "cancel"

	confirmRefreshTitle   = "Refresh dependencies for "
	confirmDaemonTitle    = "Stop Gradle daemons?"
	confirmCancelLabel    = "[Esc] Cancel"
	confirmRefreshLabel   = "[Enter] Refresh"
	confirmDaemonLabel    = "[Enter] Stop daemons"
	confirmRefreshMessage = "• Gradle re-resolves every dependency of the selected target with --refresh-dependencies.\n" +
		"• It can take several minutes and downloads artifacts from the network.\n" +
		"• Dynamic and changing versions may resolve to newer versions.\n" +
		"• Project files are not modified.\n" +
		"• Cancelling keeps dependencies already refreshed in the Gradle cache and leaves the session result as not refreshed."

	confirmDaemonMessage = "• It runs ./gradlew --stop for the Gradle version configured by this project's wrapper.\n" +
		"• It stops every daemon of that Gradle version, including busy daemons shared with other projects on this machine.\n" +
		"• Builds running in other projects on the same Gradle version can fail.\n" +
		"• Daemons of other Gradle versions are not affected.\n" +
		"• The next Gradle run starts a cold daemon and is slower.\n" +
		"• Project files are not modified."

	tileStatusDaemonIdle = "○ idle"

	daemonCanceledSummary       = "Canceled"
	daemonSuccessSummary        = "Done"
	errDaemonClosedUnexpectedly = "stop daemon closed unexpectedly"
)
