package ui

import (
	"fmt"

	"lightlaunchpad/internal/project"
)

const (
	actionSyncName          = "Sync"
	actionRefreshName       = "Refresh"
	actionRefreshTitle      = "Refresh dependencies"
	actionBuildName         = "Build"
	actionRunName           = "Run"
	actionStopName          = "Stop app"
	actionCLIToolsName      = "Android CLI"
	actionScanPreviewsName  = "Scan previews"
	actionRenderPreviewName = "Render preview"
	actionDefaultName       = "Action"

	reasonNotAndroidProject  = "Not an Android project"
	reasonEnvCheckRunning    = "Environment check is still running"
	reasonNoTargets          = "No targets discovered yet"
	reasonNoLaunchableTarget = "No launchable target is selected"
	reasonSyncFirst          = "Sync first to discover the project"
	reasonSyncMustDiscover   = "Sync must discover the project first"
	reasonNoAndroidAppModule = "No Android application module"
	reasonNoBuildVariant     = "No build variant discovered"

	fixAndroidProject  = "Run from the project root containing settings.gradle or settings.gradle.kts"
	fixEnvCheckRunning = "Wait a moment or open Environment [E] to check"
	fixDiscoverProject = "Run Sync [S] to discover the project first"
	fixDiscoverTargets = "Run Sync [S] to discover modules and targets"
	fixChooseTarget    = "Choose a target with [T], or add a launchable module and Sync again"
	fixOpenEnvironment = "Open Environment [E], resolve the requirement, then recheck with [R]"
	fixLabelPrefix     = "Fix: "

	targetPlatformDesktopLabel = "Desktop"
	kindLabelAndroidApp        = "Android app"
	kindLabelAndroidLibrary    = "Android library"
	kindLabelAndroidFeature    = "Android dynamic feature"
	kindLabelDesktopApp        = "Desktop app"
	kindLabelComposeMulti      = "Compose Multiplatform"
	kindLabelOther             = "Other"
)

func (a actionKind) title() string {
	switch a {
	case actionSync:
		return actionSyncName
	case actionRefresh:
		return actionRefreshTitle
	case actionBuild:
		return actionBuildName
	case actionRun:
		return actionRunName
	case actionStop:
		return actionStopName
	case actionStopDaemon:
		return actionStopDaemonName
	case actionCLITools:
		return actionCLIToolsName
	case actionADBTools:
		return actionADBToolsName
	case actionTests:
		return actionTestsName
	default:
		return actionDefaultName
	}
}

func actionShortLabel(a actionKind) string {
	switch a {
	case actionSync:
		return actionSyncName
	case actionBuild:
		return actionBuildName
	case actionRun:
		return actionRunName
	case actionStop:
		return actionStopName
	case actionStopDaemon:
		return actionStopDaemonLabel
	case actionRefresh:
		return actionRefreshName
	case actionCLITools:
		return actionCLIToolsName
	case actionADBTools:
		return actionADBToolsName
	case actionTests:
		return actionTestsName
	}
	return actionDefaultName
}

func actionUnavailableTitle(a actionKind) string {
	return a.title() + " unavailable"
}

func actionBlockedTitle(a actionKind) string {
	return a.title() + " blocked"
}

func exitCodeReason(code int) string {
	return fmt.Sprintf("Exit code %d", code)
}

func targetLabel(target project.Target) string {
	if target.Platform == project.PlatformDesktop {
		return targetPlatformDesktopLabel
	}
	return sanitizeText(displayVariant(target.Variant))
}

func kindLabel(kind project.Kind) string {
	switch kind {
	case project.KindAndroidApp:
		return kindLabelAndroidApp
	case project.KindAndroidLibrary:
		return kindLabelAndroidLibrary
	case project.KindAndroidDynamicFeature:
		return kindLabelAndroidFeature
	case project.KindDesktopApp:
		return kindLabelDesktopApp
	case project.KindComposeMultiplatform:
		return kindLabelComposeMulti
	default:
		return kindLabelOther
	}
}
