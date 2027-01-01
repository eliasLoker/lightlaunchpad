# Tests

Plan for a project-level Tests entry: discover test suites, run selected
suites or all suites of a test type, and read runs in the shared Output.
Shared UI and interaction rules live in [common.md](common.md); deferred work
lives in [backlog.md](backlog.md).

## Goal

After the first Sync, a secondary `Tests` tile opens a framed Tests screen
where the user can switch between test types, see discovered suites grouped by
module, run a selected suite or all suites of the active type, and read the
run log.

## First version scope

- **Types** are the active test types from CommandsBox
  `docs/architecture/testing.md`: `Unit`, `Integration` and `ViewModel`.
  Compose UI and Instrumented/platform UI tests are not planned in
  CommandsBox and are not part of the first version.
- A type tab is shown only when at least one suite of that type was
  discovered. A project with one discovered type shows no tab strip.
- A runnable suite is a module test task plus a test type. A module that has
  tests of several types appears under each matching type tab. Test cases are
  results inside a suite; running an individual test method is not part of the
  first version.
- Results and selection are kept in session only, like the rest of v1. There
  is no config file and no per-suite log history: runs use the shared Output.
- All three first-version types are host JVM tests and do not require a device,
  emulator or Android SDK beyond what Sync, Build and Run already need.

## Product flow

### Entry point

- After the first Sync the dashboard shows a secondary `Tests` tile in the
  action bar with key `T`. Before Sync the tile is hidden.
- The tile shows the last run state for the project: `○ not run`,
  `running…`, `✓ passed`, `✗ failed` or `■ cancelled`.
- The footer includes the `T` key hint under the common footer rules.

### Tests screen

A new framed screen with the familiar header, body, Output and footer:

- A type strip at the top lists discovered types in order `Unit`,
  `Integration`, `ViewModel` with suite counts, for example
  `[Unit 0] [Integration 1] [ViewModel 0]`; types without suites are omitted
  and the strip is hidden when only one type exists.
- `Tab` or clicking a tab switches the active type. Each type tab is its own
  screen: its own summary, list, actions and state. The active type defaults to
  the first discovered type and is remembered in session.
- A bordered summary card above the list reports the last run for the active
  type: passed and failed suite counts, test counts when available, total
  duration, and the tone matching the outcome.
- The list is grouped by module: module headers are not selectable, suites
  inside a module follow project model order. A suite row shows the task name
  and its last status: `○ not run`, `running…`, `✓ N passed`, `✗ M failed`,
  `■ cancelled`, with duration after a finished run.
- An empty type or project shows an explanation and a hint to add tests and
  press `R`.
- Discovery errors for a module stay visible under that module header; they do
  not hide suites from other modules.
- Footer: `up/down` select, `enter` run selected suite, `a` run all suites of
  the active type, `Tab` type, `R` rescan, `l` log, `esc` back to the
  dashboard.
- Mouse: tabs switch the type, rows select like other lists, and footer
  actions activate their keys; hover and press states follow common mouse
  rules.

### Runs

- `enter` runs the focused suite. `a` runs every suite of the active type in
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

### Discovery

- Test suites are discovered by Gradle only; project files are never modified.
- Discovery runs after Sync and can be refreshed with `R` on the Tests screen
  to pick up newly added tests. Adding a test does not require a new Sync.
- Gradle test tasks do not distinguish `Unit`, `Integration` and `ViewModel`:
  all of them run through the same per-module JVM test task. Type
  classification therefore follows a convention documented in CommandsBox
  `docs/architecture/testing.md` and implemented by LightLaunchpad on
  discovered test classes.
- Modules without tests are omitted.

## Technical design

- New domain package `internal/tests`, free of UI imports: test types, suite
  records, discovery results, run planning and result parsing.
- Gradle init script discovery reports test tasks and test classes per module;
  the same classification convention maps them to the three types.
- Runs reuse the shared `runner` and task pipeline: streaming, process-group
  cancellation, Output lifecycle.
- UI adds a Tests page as a page-level state with its own key handling, type
  tabs, footer hints and mouse regions; strings live in a new
  `internal/ui/text_tests.go`, styles in `theme.go`.
- Per-suite run state is stored in session keyed by module, task and type;
  `R` rescan keeps matching results and marks new suites as `not run`.

## Out of scope for the first version

- Device and instrumented test types, Compose UI tests, screenshot tests and
  benchmarks. The type model is extensible so new types get their own tab and
  screen without redesign.
- Multi-select marking and running a subset of suites across a type; first
  version runs the focused suite or all suites of the active type.
- Per-suite log history; first version keeps one current or last task log in
  the shared Output.
- Running an individual test method or filtering by test name.
- Persisting results across app restarts.

## Tasks

Status is one of `Ready`, `In progress`, `Blocked` or `Done`.

### Type model and discovery

| ID | Status | Task |
|----|--------|------|
| 1.1 | Ready | Agree and document the test-class classification convention for `Unit`, `Integration` and `ViewModel` in CommandsBox `docs/architecture/testing.md` so LightLaunchpad can classify discovered host JVM test classes |
| 1.2 | Ready | Add `internal/tests` domain package: test type, suite key `(module, task, type)`, discovery records and session result model; no UI imports |
| 1.3 | Ready | Extend Gradle init-script discovery to list test tasks and test classes per module and classify them into the three types |
| 1.4 | Ready | Handle `R` rescan, per-module discovery failures and modules with no tests |
| 1.5 | Ready | Add unit tests for discovery parsing and classification with fake Gradle output |

### Runs and results

| ID | Status | Task |
|----|--------|------|
| 2.1 | Ready | Plan runs for the focused suite and for all suites of the active type: module order, continue after failures, filter test classes by type when a task mixes types |
| 2.2 | Ready | Run plans through the shared runner with streamed output, process-group cancellation and one task at a time |
| 2.3 | Ready | Parse per-suite outcome, passed and failed counts and duration; keep session state and the last-run aggregate per type |
| 2.4 | Ready | Add preconditions and blockers, discovery states and completion sounds for test runs |
| 2.5 | Ready | Add unit tests for run planning, result parsing, cancellation and failures |

### Tests screen

| ID | Status | Task |
|----|--------|------|
| 3.1 | Ready | Add the `Tests` dashboard tile with key `T`, footer hint and last-run status after the first Sync |
| 3.2 | Ready | Add the Tests page with type tabs, summary card and per-type suite list grouped by modules with non-selectable headers |
| 3.3 | Ready | Implement suite statuses, progress line during runs and selection preservation after runs and `R` rescan |
| 3.4 | Ready | Implement the shared Output lifecycle on the Tests page: expanded while running and after failure or cancellation, compact after success, full-screen `l` returning to Tests |
| 3.5 | Ready | Implement keys and mouse controls (`enter`, `a`, `Tab`, `R`, `l`, `esc`), footer hints, empty states and blocker messages |
| 3.6 | Ready | Add strings in `text_tests.go`, styles in `theme.go` and UI tests for tabs, lists, states, keys and Output |

### Verification and docs

| ID | Status | Task |
|----|--------|------|
| 4.1 | Ready | Verify manually in CommandsBox: `Integration` tab lists `:data` `jvmTest`, selective and all-suite runs work, logs and cancellation work, project files stay untouched |
| 4.2 | Ready | Update [common.md](common.md), [roadmap.md](roadmap.md), [backlog.md](backlog.md), the README and this spec |
| 4.3 | Ready | Run `go test ./...`, `go vet ./...` and `gofmt -l .` |

## Acceptance

- After the first Sync the dashboard shows the `Tests` tile; before Sync it is
  hidden, and project files are never modified.
- The Tests screen shows only test types discovered in the project, in order
  `Unit`, `Integration`, `ViewModel`; a single discovered type hides the tab
  strip.
- Suites are grouped by module with non-selectable headers; switching tabs
  keeps each type's own list, selection and results.
- `enter` runs only the focused suite and `a` runs all suites of the active
  type, continuing after failures; statuses and counts update per suite.
- Running shows progress and streamed Output; failure keeps Output expanded,
  success collapses it, `l` opens full-screen Output and `esc` returns to
  Tests from full-screen.
- A failing module during discovery stays visible with its error without
  hiding other modules; `R` picks up newly added tests.
- Cancellation stops the whole process group and marks the run cancelled
  without changing other suite states.
