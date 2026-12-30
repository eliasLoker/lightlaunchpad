package ui

import "time"

const (
	buildCanceledSummary       = "Canceled"
	errBuildClosedUnexpectedly = "build closed unexpectedly"
)

func buildSuccessSummary(d time.Duration) string {
	return "Built · " + shortDuration(d)
}
