package ui

import "time"

const (
	targetsTitle                    = "Targets"
	targetDrawerKeys                = " [↑↓ wheel] [Enter] [Esc]"
	deviceDrawerKeys                = " [↑↓ wheel] [Enter] [R] [Esc]"
	notLaunchableSuffix             = " · not launchable"
	targetSelectionUnavailableTitle = "Target selection unavailable"
	targetSyncRunningSummary        = "Running…"
	targetSyncSyncedSummary         = "Synced"
	targetSyncFailedSummary         = "Failed"
	targetSyncCanceledSummary       = "Canceled"
	targetSyncRefreshedSummary      = "Refreshed"
	targetSyncNeededSummary         = "Sync needed"

	hintCopyUpdate   = "copy update"
	hintLog          = "log"
	hintQuit         = "quit"
	hintCancel       = "cancel"
	hintScroll       = "scroll"
	hintPage         = "page"
	hintClose        = "close"
	hintToggle       = "toggle"
	hintTopTail      = "top / tail"
	hintSelect       = "select"
	hintChooseTarget = "choose target"
	hintOpen         = "open"
	hintRefresh      = "refresh"
	hintRecheck      = "recheck"
	hintSync         = "sync"
	hintTargets      = "targets"
	hintEnv          = "env"
	hintBuild        = "build"
	hintStopApp      = "stop app"
	hintRun          = "run"
	hintTarget       = "target"
	hintDevice       = "device"
	hintCLITools     = "Android CLI"
	hintTests        = "tests"
	hintBack         = "back"
	hintWiden        = "widen"
	hintWidenArrow   = "◂▸"

	soundKey      = "M"
	soundOnLabel  = "sound on"
	soundOffLabel = "sound off"

	actionSubtitleSyncDiscover = "discover & resolve"
	actionSubtitleSyncResolve  = "resolve deps"
	actionSubtitleBuild        = "assemble app"
	actionSubtitleRun          = "launch app"
	actionSubtitleStop         = "close app"
	actionSubtitleRefresh      = "re-resolve deps"
	actionSubtitleCLITools     = "previews"

	actionStopRunningSummary = "running"

	tileStatusLocked         = "locked"
	tileStatusBlocked        = "blocked"
	tileStatusStopRunning    = "● running"
	tileStatusRunning        = "running…"
	tileStatusSynced         = "✓ synced"
	tileStatusBuilt          = "✓ built"
	tileStatusExited         = "✓ exited"
	tileStatusLaunched       = "✓ launched"
	tileStatusRefreshed      = "✓ refreshed"
	tileStatusDone           = "✓ done"
	tileStatusFailed         = "✗ failed"
	tileStatusCancelled      = "■ cancelled"
	tileStatusDiscover       = "● discover"
	tileStatusNeedsSync      = "! needs sync"
	tileStatusNotBuilt       = "○ not built"
	tileStatusNotRefreshed   = "○ not refreshed"
	tileStatusReady          = "● ready"
	tileStatusChooseDevice   = "! choose device"
	tileStatusNoReadyDevice  = "! no ready device"
	tileStatusNoDevice       = "✗ no device"
	tileStatusCLINotChecked  = "○ not checked"
	tileStatusCLIFound       = "✓ found"
	tileStatusCLIMissing     = "✗ not found"
	tileStatusCLIUnsupported = "✗ unsupported"

	compactRefreshLabel = "REFRESH DEPS"
	compactRunLabel     = "RUN"
	compactStopLabel    = "STOP APP"

	readinessCheckingEnvironment  = "Checking environment…"
	readinessInitialSync          = "● Initial sync needed · press [S] or click SYNC to analyze the project & find targets"
	readinessNoLaunchableTargets  = "✗ No launchable targets discovered"
	readinessAddLaunchableFix     = "Add an Android app, desktop app, or Compose Multiplatform module, then Sync again [S]"
	readinessNoLaunchableSelected = "! No launchable target selected · press [T] to choose or Sync again"

	readinessTagSync       = "SYNC"
	readinessTagRefresh    = "REFRESH"
	readinessTagBuild      = "BUILD"
	readinessTagRun        = "RUN"
	readinessTagTask       = "TASK"
	readinessTagStopDaemon = "STOP DAEMON"

	readinessSyncNeeded    = "! SYNC needed"
	readinessSyncSynced    = "● SYNC synced"
	readinessSyncFailed    = "✗ SYNC failed"
	readinessSyncCancelled = "■ SYNC cancelled"
	readinessSyncRunning   = "● SYNC running"
	readinessSyncBlocked   = "✗ SYNC blocked"

	readinessBuildNotBuilt    = "! BUILD not built"
	readinessBuildPrefix      = "● BUILD"
	readinessBuildBuiltSuffix = " built"
	readinessBuildFailed      = "✗ BUILD failed"
	readinessBuildCancelled   = "■ BUILD cancelled"
	readinessBuildRunning     = "● BUILD running"
	readinessBuildBlocked     = "✗ BUILD blocked"

	readinessRunBlocked       = "✗ RUN blocked"
	readinessRunRunning       = "● RUN running"
	readinessRunExited        = "● RUN exited"
	readinessRunFailed        = "✗ RUN failed"
	readinessRunStopped       = "■ RUN stopped"
	readinessRunStarting      = "● RUN starting"
	readinessRunReady         = "● RUN ready"
	readinessRunLaunched      = "● RUN launched"
	readinessRunCancelled     = "■ RUN cancelled"
	readinessRunPrefix        = "● RUN "
	readinessRunChooseDevice  = "! RUN choose device"
	readinessRunNoReadyDevice = "! RUN no ready device"
	readinessRunNoDevice      = "✗ RUN no device"

	updateCopiedTmux           = "Copied update command to the tmux buffer (paste with prefix + ])"
	updateCopiedClipboard      = "Copied update command to clipboard"
	updateClipboardUnavailable = "Clipboard tools unavailable; sent copy request to the terminal"
	updatePasteHint            = "If pasting fails, copy the command from Output with [L]"
)

func actionTag(a actionKind) string {
	switch a {
	case actionSync:
		return readinessTagSync
	case actionRefresh:
		return readinessTagRefresh
	case actionStopDaemon:
		return readinessTagStopDaemon
	case actionBuild:
		return readinessTagBuild
	case actionRun:
		return readinessTagRun
	}
	return readinessTagTask
}

func (m Model) actionSubtitle(a actionKind) string {
	switch a {
	case actionSync:
		if len(m.projectModel.Modules) == 0 {
			return actionSubtitleSyncDiscover
		}
		return actionSubtitleSyncResolve
	case actionBuild:
		return actionSubtitleBuild
	case actionRun:
		return actionSubtitleRun
	case actionStop:
		return actionSubtitleStop
	case actionRefresh:
		return actionSubtitleRefresh
	case actionStopDaemon:
		return actionSubtitleStopDaemon
	case actionCLITools:
		return actionSubtitleCLITools
	case actionADBTools:
		return actionADBToolsSubtitle
	}
	return ""
}

func readinessRunExitedSummary(d time.Duration) string {
	return readinessRunExited + " " + shortDuration(d)
}

func readinessRunLaunchedSummary(d time.Duration) string {
	return readinessRunLaunched + " " + shortDuration(d)
}

func updateHeading(latest string) string {
	return "Update to v" + latest + ":"
}
