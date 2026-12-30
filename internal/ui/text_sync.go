package ui

import (
	"time"

	"lightlaunchpad/internal/sync"
)

const (
	syncCanceledSummary       = "Canceled"
	syncFailedReason          = "Sync failed"
	errSyncClosedUnexpectedly = "sync closed unexpectedly"
	errSyncFinishedNoResult   = "sync finished without result"
)

func phaseLabel(phase sync.Phase) string {
	switch phase {
	case sync.PhaseConfigure:
		return "Configure project"
	case sync.PhaseDiscoverModules:
		return "Discover modules"
	case sync.PhaseDiscoverVariants:
		return "Discover variants"
	case sync.PhaseResolveDependencies:
		return "Resolve dependencies"
	default:
		return string(phase)
	}
}

func syncSuccessSummary(d time.Duration) string {
	return "Synced · " + shortDuration(d)
}

func syncRefreshedSummary(d time.Duration) string {
	return "Dependencies refreshed · " + shortDuration(d)
}
