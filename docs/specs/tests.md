# Tests

Plan for a project-level Tests entry: discover test suites from Gradle test
tasks, run a focused task or every task in the active tab, and read runs in the
shared Output. Shared UI and interaction rules live in
[common.md](common.md); deferred work lives in [backlog.md](backlog.md).

## Goal

After the first Sync, a secondary `Tests` tile opens a framed Tests screen
where the user can see test tasks discovered in the project, run a selected
task or all tasks on the active tab, and read the run log.

## Design principle

A test suite is a Gradle test task in a module: `(module, task)`. The project
defines its own suites by declaring tasks and source sets; LightLaunchpad
never classifies test classes and never requires a naming convention,
annotations or a particular test library.

- No `Unit` / `Integration` / `ViewModel` types.
- No class-name suffix rules.
- No semantic guessing from source code.

## First version scope

- A suite is a module plus one host JVM Gradle test task, for example
  `:data:jvmTest` or `:app:testDebugUnitTest`.
- A module with several test tasks contributes several suites.
- A tab is a distinct test task name across the project. A tab is shown only
  when at least one suite with that task name was discovered; a project with
  one distinct task name shows no tab strip.
- Tabs are ordered by first appearance while walking modules in project model
  order and tasks in discovery order within each module.
- Cases are results inside a suite; running an individual test method is not
  part of the first version.
- Results and selection are kept in session only, like the rest of v1. There
  is no config file and no per-suite log history: runs use the shared Output.
- All first-version suites are host JVM tests and do not require a device,
  emulator or Android SDK beyond what Sync, Build and Run already need.
- Test frameworks are not tabs. A framework label on suites is deferred.

## Product flow

### Entry point

- After the first Sync the dashboard shows a secondary `Tests` tile in the
  action bar with key `T`. Before Sync the tile is hidden.
- The tile shows the last run state for the project: `○ not run`,
  `running…`, `✓ passed`, `✗ failed` or `■ cancelled`.
- The footer includes the `T` key hint under the common footer rules.

### Tests screen

A new framed screen with the familiar header, body, Output and footer:

- A tab strip at the top lists discovered task names with suite counts, for
  example `[jvmTest 2] [integrationTest 1]`; tasks without suites are omitted
  and the strip is hidden when only one task name exists.
- `Tab`, `Shift+Tab`, `←`/`→` or clicking a tab switches the active task. Each
  tab is its own screen: its own summary, list, actions and state. The active
  tab defaults to the first discovered task and is remembered in session.
- A bordered summary card above the list reports the last run for the active
  tab: passed and failed suite counts, test counts when available, total
  duration, and the tone matching the outcome.
- The list is grouped by module: module headers are not selectable, suites
  inside a module follow project model order. A suite row shows the task name
  and its last status: `○ not run`, `running…`, `✓ N passed`, `✗ M failed`,
  `■ cancelled`, with duration after a finished run.
- An empty tab or project shows an explanation and a hint to add tests and
  press `R`.
- Discovery errors for a module stay visible under that module header; they do
  not hide suites from other modules.
- Footer: `up/down` select, `enter` run selected suite, `a` run all suites of
  the active tab, `←→` task, `R` rescan, `l` log, `esc` back to the
  dashboard.
- Mouse: tabs switch the task, rows select like other lists, and footer
  actions activate their keys; hover and press states follow common mouse
  rules.

### Runs

- `enter` runs the focused suite. `a` runs every suite on the active tab in
  module order; a failing suite does not stop the remaining suites.
- A run is one cancellable task under the common execution rules: streamed
  output, action keys locked, `esc` cancels the process group, one task at a
  time.
- While running, the screen shows a progress line such as
  `Running 2/3 · :data:jvmTest` and the streamed Output below the list. Suite
  statuses update as each suite finishes.
- On failure or cancellation Output stays expanded; on success it collapses to
  the compact tail. `l` opens full-screen Output; `esc` from full-screen
  returns to the Tests screen, not the dashboard.
- The last run log stays available on the dashboard through the shared
  Output.
- Completion sounds follow the existing task rules: success plays the click,
  failure the thump; cancellation is silent.
- Unavailable actions show the reason and fix in the summary area instead of
  ignoring the key.

## Discovery

- Test suites are discovered by Gradle only; project files are never modified.
- Discovery runs after Sync and can be refreshed with `R` on the Tests screen
  to pick up newly added tests or tasks. Adding a test does not require a new
  Sync.
- The Gradle init script reports every Gradle `Test` task per module. Gradle
  `Test` tasks are host JVM tests; Kotlin/JS, Wasm and Kotlin/Native test tasks
  are not `Test` tasks and are not reported. No task-name heuristic is applied,
  so a custom JVM `Test` task keeps its name; device and instrumented tasks are
  not `Test` tasks and are not reported. Android variant tasks may produce
  separate suites; collapsing variants is out of scope.
- Inspection errors are reported per module and do not hide suites from other
  modules.
- No source scanning and no class classification are performed for discovery.
  A module with no host test tasks is omitted.
- A test task that currently has no tests still appears as a suite after
  discovery; an empty run finishes as passed with zero tests.

## Technical design

- New domain package `internal/tests`, free of UI imports: suite model keyed by
  `(module, task)`, discovery results, run planning and result parsing.
- Gradle init script discovery reports every `Test` task per module; no class
  list, no source scanning and no task-name filtering.
- Runs reuse the shared `runner` and task pipeline: streaming, process-group
  cancellation, Output lifecycle. Running a suite runs the Gradle task path
  without `--tests` filtering.
- Suite status comes from Gradle test result markers per task, not from
  filtering classes.
- UI adds a Tests page as a page-level state with its own key handling, task
  tabs, footer hints and mouse regions; strings live in a new
  `internal/ui/text_tests.go`, styles in `theme.go`.
- Per-suite run state is stored in session keyed by `(module, task)`; `R`
  rescan keeps matching results and marks new suites as `not run`.

## Out of scope for the first version

- Semantic test types (`Unit`, `Integration`, `ViewModel`) and any
  class-name, package, annotation or file-layout convention.
- Tabs or runs grouped by test framework. Detecting JUnit 4 / JUnit 5 /
  kotlin.test from imports as a display label is deferred.
- Device and instrumented test types, Compose UI tests, screenshot tests and
  benchmarks.
- Collapsing Android debug/release variant tasks into one suite.
- Multi-select marking and running a subset of suites across a tab; first
  version runs the focused suite or all suites on the active tab.
- Per-suite log history; first version keeps one current or last task log in
  the shared Output.
- Running an individual test method or filtering by test name.
- Persisting results across app restarts.

## Tasks

Status is one of `Ready`, `In progress`, `Blocked` or `Done`.

### Suite model and discovery

| ID | Status | Task |
|----|--------|------|
| 1.1 | Done | Replace `internal/tests` type model with suite key `(module, task)`; remove `Type`, `Classify` and class-name tests |
| 1.2 | Done | Change Gradle discovery to report all host JVM test tasks per module and drop source scanning used for class classification |
| 1.3 | Done | Update discovery parser, `R` rescan, per-module errors and modules without tasks |
| 1.4 | Done | Add unit tests for task discovery parsing, suite normalization and classification removal |
| 1.5 | Done | Report every Gradle `Test` task without task-name filtering and report inspection errors per module |

### Runs and results

| ID | Status | Task |
|----|--------|------|
| 2.1 | Done | Plan runs for the focused suite and all suites on a tab in module order, continuing after failures |
| 2.2 | Done | Run suites through the shared runner without `--tests` class filters: streamed output, process-group cancellation, one task at a time |
| 2.3 | Done | Parse per-suite outcome, passed and failed counts and duration; keep session state keyed by `(module, task)` and the last-run aggregate per tab |
| 2.4 | Done | Keep preconditions, blockers, discovery states and completion sounds for test runs |
| 2.5 | Done | Update unit tests for run planning, result parsing, cancellation and failures |
| 2.6 | Done | Plan all-suite runs in the module order shown on the Tests page |

### Tests screen

| ID | Status | Task |
|----|--------|------|
| 3.1 | Done | Keep the `Tests` dashboard tile with key `T`, footer hint and last-run status after the first Sync |
| 3.2 | Done | Change the Tests page to task-name tabs, summary card and per-tab suite list grouped by modules with non-selectable headers; hide strip for one task |
| 3.3 | Done | Keep suite statuses, progress line and selection preservation after runs and `R` rescan, keyed by `(module, task)` |
| 3.4 | Done | Keep the shared Output lifecycle on the Tests page: expanded while running and after failure or cancellation, compact after success, full-screen `l` returning to Tests |
| 3.5 | Done | Update keys and mouse controls (`enter`, `a`, `Tab`, `←`/`→`, `R`, `l`, `esc`), footer hints, empty states and blocker messages |
| 3.6 | Done | Update strings in `text_tests.go`, styles in `theme.go` and UI tests for task tabs, lists, states, keys and Output |

### Verification and docs

| ID | Status | Task |
|----|--------|------|
| 4.1 | Ready | Verify manually across project configurations (Android-only with unit test variants, mixed Compose Multiplatform with iOS targets, desktop/JVM, custom `Test` task names, project without tests): suites and tabs list discovered modules, focused and all-suite runs work and follow list order, logs and cancellation work, project files stay untouched |
| 4.2 | Done | Update [common.md](common.md), [roadmap.md](roadmap.md), [backlog.md](backlog.md), the README and this spec, including removing the old type convention |
| 4.3 | Done | Run `go test ./...`, `go vet ./...` and `gofmt -l .` |
| 4.4 | Done | Verify real-project discovery across Android, mixed Compose Multiplatform, custom-name and no-test projects: non-JVM targets are omitted, custom `Test` tasks are reported, modules without tests produce no suites |

## Acceptance

- Test suites are discovered only from Gradle test tasks; no test class name,
  package, annotation or file layout affects discovery or grouping.
- A suite is a module plus test task; a module with several tasks shows one
  suite per task.
- Tabs are distinct task names; a single task name hides the tab strip.
- `Tab`/`Shift+Tab`, `←`/`→`, and tab clicks switch the active task.
- Suites are grouped by module with non-selectable headers; switching tabs
  keeps each tab's own list, selection and results.
- `enter` runs only the focused suite and `a` runs all suites on the active
  tab, continuing after failures; statuses and counts update per suite.
- Running shows progress and streamed Output; failure keeps Output expanded,
  success collapses it, `l` opens full-screen Output and `esc` returns to
  Tests from full-screen.
- A failing module during discovery stays visible with its error without
  hiding other modules; `R` picks up newly added tests and tasks.
- Cancellation stops the whole process group and marks the run cancelled
  without changing other suite states.
