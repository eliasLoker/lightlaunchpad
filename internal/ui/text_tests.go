package ui

import (
	"fmt"
	"time"

	"lightlaunchpad/internal/tests"
)

const (
	actionTestsName     = "Tests"
	actionTestsSubtitle = "run project tests"

	tileStatusTestsNotRun = "○ not run"
	tileStatusTestsPassed = "✓ passed"

	testsTypeUnit        = "Unit"
	testsTypeIntegration = "Integration"
	testsTypeViewModel   = "ViewModel"

	testsSummaryTitle       = "Last run"
	testsSummaryNotRun      = "○ not run"
	testsSummarySuitesLabel = "Suites"
	testsSummaryTestsLabel  = "Tests"
	testsDurationLabel      = "Duration"
	testsSummaryPassed      = "passed"
	testsSummaryFailed      = "failed"
	testsSummaryCancelled   = "cancelled"
	testsSummarySkipped     = "skipped"
	testsSummaryPassedMark  = "✓ passed"
	testsSummaryFailedMark  = "✗ failed"
	testsSummaryCancelMark  = "■ cancelled"

	testsSuiteNotRun      = "○ not run"
	testsSuiteRunning     = "running…"
	testsSuiteCancelled   = "■ cancelled"
	testsSuitePassedFmt   = "✓ %d passed"
	testsSuiteFailedFmt   = "✗ %d failed"
	testsSuiteFailedPlain = "✗ failed"

	testsDiscoveryNotStarted = "Tests have not been discovered yet"
	testsDiscoveryRunning    = "Discovering tests…"
	testsDiscoveryFailed     = "Test discovery failed"
	testsDiscoveryWaitingFix = "Wait for discovery to finish or press [R] to rescan."
	testsDiscoverySyncFix    = "Run Sync [S] to discover the project, then open Tests again."
	testsDiscoveryFailedFix  = "Fix the Gradle error, then press [R] to rescan."
	testsDiscoveryRescan     = "Test discovery is already running"

	testsEmptyTitle       = "No tests found"
	testsEmptyExplanation = "No Unit, Integration or ViewModel test suites were discovered in this project."
	testsEmptyHint        = "Add tests following the project convention, then press [R] to rescan."

	testsRunSuiteHint = "run suite"
	testsRunAllHint   = "run all"
	testsTypeHint     = "type"
	testsRescanHint   = "rescan"

	testsUnavailableTitle = "Tests unavailable"
	testsBlockedTitle     = "Tests blocked"

	testsTypeSwitchTitle  = "Type switching unavailable"
	testsLogTitle         = "Test log unavailable"
	testsReasonSingleType = "Only one test type was discovered"
	testsReasonNoOutput   = "No test output is available yet"
	testsFixSingleType    = "Add tests of another type and press [R] to rescan"
	testsFixNoOutput      = "Run a test suite with [Enter] or [A], then open the log with [L]"

	testsReasonEnvCheck    = "Environment check is still running"
	testsReasonNotProject  = "Not an Android or Gradle project"
	testsReasonNoSuites    = "No test suites in this type"
	testsReasonNoSelection = "No test suite is selected"
	testsReasonDiscovery   = "Test discovery is still running"
	testsReasonFailed      = "Test discovery failed"

	testsFixEnvCheck    = "Wait a moment or open Environment [E] to check"
	testsFixNotProject  = "Run from the project root containing settings.gradle or settings.gradle.kts"
	testsFixNoSuites    = "Add tests and press [R] to rescan"
	testsFixNoSelection = "Select a suite with up/down or press [A] to run all"
	testsFixDiscovery   = "Wait for discovery to finish or press [R] to rescan"
	testsFixFailed      = "Fix the Gradle error, then press [R] to rescan"

	testsRunStartFailedPrefix = "Could not start tests: "
	testsRunClosedUnexpected  = "Test run ended unexpectedly"
)

func testsTypeLabel(testType tests.Type) string {
	switch testType {
	case tests.TypeUnit:
		return testsTypeUnit
	case tests.TypeIntegration:
		return testsTypeIntegration
	case tests.TypeViewModel:
		return testsTypeViewModel
	}
	return string(testType)
}

func testsTabLabel(testType tests.Type, count int) string {
	return fmt.Sprintf("[%s %d]", testsTypeLabel(testType), count)
}

func testsProgress(index, total int, taskPath string) string {
	return fmt.Sprintf("Running %d/%d · %s", index, total, taskPath)
}

func testsSuitePassed(count int) string {
	return fmt.Sprintf(testsSuitePassedFmt, count)
}

func testsSuiteFailed(count int) string {
	if count <= 0 {
		return testsSuiteFailedPlain
	}
	return fmt.Sprintf(testsSuiteFailedFmt, count)
}

func testsDuration(duration time.Duration) string {
	if duration <= 0 {
		return ""
	}
	return shortDuration(duration)
}

func testsSummarySuites(passed, failed, cancelled int) string {
	return fmt.Sprintf("%s: %d %s · %d %s · %d %s",
		testsSummarySuitesLabel,
		passed, testsSummaryPassed,
		failed, testsSummaryFailed,
		cancelled, testsSummaryCancelled,
	)
}

func testsSummaryTests(passed, failed, skipped int) string {
	return fmt.Sprintf("%s: %d %s · %d %s · %d %s",
		testsSummaryTestsLabel,
		passed, testsSummaryPassed,
		failed, testsSummaryFailed,
		skipped, testsSummarySkipped,
	)
}

func testsSummaryDuration(duration time.Duration) string {
	return fmt.Sprintf("%s: %s", testsDurationLabel, testsDuration(duration))
}

func testsSummaryStatusText(status tests.Status) string {
	switch status {
	case tests.StatusPassed:
		return testsSummaryPassedMark
	case tests.StatusFailed:
		return testsSummaryFailedMark
	case tests.StatusCancelled:
		return testsSummaryCancelMark
	}
	return testsSummaryNotRun
}

func testsRunStartFailed(err error) string {
	return testsRunStartFailedPrefix + sanitizeText(err.Error())
}
