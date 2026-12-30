# Screenshots via Android CLI

Plan for a CLI tools screen and project-wide Compose preview screenshots
rendered with the `android` CLI (Android CLI), without a device or Android
Studio. Shared behavior and UI rules live in [common.md](common.md); product
scope lives in [roadmap.md](roadmap.md); deferred work lives in
[backlog.md](backlog.md).

## Goal

After the first Sync, a project-level `CLI tools` entry opens a screen where
the user can check whether Android CLI is available and render Compose
`@Preview` functions to PNG files and open them in the system image viewer.

Rules:

- Previews are discovered and rendered only by the `android` CLI; the app does
  not parse Kotlin files itself.
- No bulk rendering: only the selected preview is rendered.
- Project files are never modified. Generated PNGs live outside the project
  and remain available for reopening after they are rendered.
- The CLI check is optional and never blocks Sync, Build or Run.

## Product flow

### Entry point

- The dashboard shows a secondary `CLI tools` tile in the action bar (key `c`)
  after the initial Sync has discovered the project and the project has at
  least one Android module. It stays available regardless of the selected
  target, including when a desktop target is selected.
- Desktop-only projects and projects before the first Sync do not show the
  tile.
- The footer includes the `c` key hint under the common footer rules.

### CLI tools screen

A new framed screen with the familiar header, body and footer:

- The top block reports the Android CLI status: found with path and version, or
  not found. `R` rechecks the CLI status.
- Below is the list of CLI tools; the first and only v1 tool is
  `Screenshots`.
- CLI found and supported: `Screenshots` is enabled and `enter` opens the
  preview list.
- CLI not found or unsupported (for example, too old to provide
  `android preview`): the screen explains why the section is empty and shows
  the install or upgrade hint for the current OS with a link to the official
  Android CLI docs. The `Screenshots` entry stays visible but disabled, with
  the reason shown next to it instead of a silent dead key.
- Footer: `enter` open, `R` recheck, `esc` back to the dashboard.

Entering this screen rechecks the CLI if it has not been checked in this
session; `R` always forces a fresh check.

### Preview discovery

- Discovery starts when the `Screenshots` section is opened.
- It runs `android preview list` for every Android module in the project,
  sequentially, using the module's default variant (normally debug). This
  includes application and library Android modules.
- Discovery is a normal task: streamed output, action keys locked, `esc`
  cancels the whole process group and returns to the CLI tools screen.
- Progress is determinate by module count (`Scanning 2/5: :feature-login`).
  Inside one module the CLI offers no percentage, so the current module shows
  a spinner and streamed output; the full log is available through `l`.
- Module order follows the project model. A module failure does not fail the
  whole discovery: the error is kept for that module, remaining modules are
  still scanned. Unknown CLI/output failures are reported on the list screen
  with a hint to retry with `R` or open the log.
- The list becomes interactive when discovery finishes.
- If no previews are found, the screen shows an empty state explaining that
  the project has no Compose `@Preview` functions.

### Preview list

The list is a three-level hierarchy `module -> file -> preview`:

```
:app
  HomeScreen.kt
    HomeScreenPreview              ✓ generated
    HomeScreenDarkPreview
  ProfileScreen.kt
    ProfilePreview                 ✓ generated

:feature-profile
  ProfileScreen.kt
    ProfileEditPreview
```

- Module headers and file headers are not selectable; `up/down` moves between
  preview rows only.
- Modules are ordered as in the project model; files inside a module by
  relative path; previews inside a file in the order returned by CLI.
- A module without previews is omitted. A failed module stays visible with its
  error under the module header.
- A preview is identified by module, variant, file and fully qualified preview
  name; duplicate file or preview names in different modules do not collide.
- A preview with a PNG already present in the cache shows a `✓ generated`
  marker. Generated state is checked when the list is built and after `R`.
- Cached images are not shown as separate entries: they appear on their preview
  rows, and stale files that no longer match a discovered preview are ignored
  in v1.
- Footer: `up/down` select, `enter` render and open, `o` open generated,
  `R` rescan, `esc` back to CLI tools, `l` log. On a generated row the render
  hint reads `enter regenerate`.
- `o` opens the cached PNG for the selected preview without running the CLI.
  If the preview has no generated PNG, the status line explains that and
  points to `enter`; an opener failure shows the reason on the list.
- `R` restarts discovery, discards the current results and resets the cursor
  to the first preview when the new list is ready.
- `esc` returns to the CLI tools screen.

### Render and open

- `enter` on a selected preview runs
  `android preview render <target> --fqn=<fqn> --output=<dir>` for that
  preview only.
- Rendering is a normal task with a spinner and streamed output; `esc`
  cancels it and stays on the preview list. Only one task runs at a time under
  the common execution rules.
- Every `enter` renders the preview fresh; cached images are never used to skip
  rendering. The PNG is written to the preview cache outside the project and
  overwritten at the same path on the next render of the same preview. A
  separate regenerate action is not needed: on a generated row `enter` is
  regenerate and open. The old file is not deleted before rendering, so a
  failed render leaves the previous image intact.
- `o` on a generated preview opens its cached PNG without rendering. After a
  successful render the row switches to `✓ generated` and its footer hint
  changes to `enter regenerate`.
- On success the PNG is opened in the system viewer (`open` on macOS,
  `xdg-open` on Linux, the default opener on Windows). Opening is detached
  from the TUI process and does not block it.
- After the render command completes the screen remains on the preview list
  with the same selection and scroll position; a status line reports that the
  image was opened.
- A render failure or an opener failure keeps the user on the list, shows the
  failure reason and points to `l` for the full log.
- `esc` from the list returns to the CLI tools screen; `esc` from CLI tools
  returns to the dashboard with its previous state preserved.

## Technical design

- New domain package `internal/androidcli` (or equivalent), free of UI imports:
  CLI detection (path, version, supported status), preview listing, render
  invocation, output parsing, OS opener selection and PNG cache paths.
- Environment check for the CLI is separate from the required project checks:
  it must not affect `SyncReady`, `FailedChecks`, readiness or blockers for
  Sync, Build and Run.
- UI adds a CLI tools screen and a previews screen as page-level states, not
  drawers, with their own key handling, footer hints and strings in a new
  `text_cli.go`; styles live in `theme.go`.
- Discovery and render reuse the shared `runner` and task pipeline (streaming,
  process-group cancellation, one task at a time, Output lifecycle).
- The list screen keeps per-module scan results and per-preview render state;
  navigation and selection are preserved across the render task.
- Preview cache root is `os.UserCacheDir()/lightlaunchpad/previews/`, with a
  fallback to `os.TempDir()` when the user cache directory is unavailable.
- Each preview gets its own directory keyed by a hash of project directory,
  module, variant, relative file path and FQN, so identical preview or file
  names in different modules or projects do not collide and paths stay safe
  with spaces or special characters.
- The cache path is never inside the project root. If a resolved cache path
  would fall under the project directory, rendering uses the temporary fallback
  directory instead.
- Generated state is per preview and is derived from the cache file on list
  build or rescan; the cache is not used as a render-skip cache.

## Spikes

Spikes S1–S3 are required only for tasks that execute the real Android CLI
or depend on its output. The missing-CLI slice (detection without a version
check, dashboard tile, CLI tools screen in the not-found state) is implemented
and tested with a fake environment first and does not wait for S1. Once the
Android CLI is installed, the spikes unblock the rest.

| ID | Status | Spike |
|----|--------|-------|
| S1 | Blocked | Install the current Android CLI and inspect `--version`, `preview list`, `preview render` and `preview release`: flags, output format, file paths, machine-readable options, exit codes and version requirements. Blocked on installing the Android CLI |
| S2 | Blocked | Run discovery and render on a real multi-module project (app, library, flavors, Compose Multiplatform, duplicate preview/file names, no-preview module, failing module): verify variant syntax, timing, partial failures, whether list builds, and that project files are untouched. Waits for S1 |
| S3 | Blocked | Verify the system-opener behavior and generated PNG paths on supported platforms, including spaces in paths and viewer reuse when a file is overwritten. Waits for S1 |

Spike findings must be recorded in this document or in the tasks below before
the affected implementation task is marked `Done`.

## Tasks

Status is one of `Ready`, `In progress`, `Blocked` or `Done`.

The missing-CLI slice starts now: tasks 1.1, 2.1, 2.2, 2.3, 2.4 and 5.3 are
`Ready`. Everything marked `Blocked` runs the real CLI or depends on its
output and waits for the spikes after the Android CLI is installed.

### Discovery and parsing

| ID | Status | Task |
|----|--------|------|
| 1.1 | Done | Add `internal/androidcli` detection for the missing-CLI state: look up `android` on `PATH` and return a not-found result when absent, without executing it |
| 1.2 | Blocked | Read `android --version` and classify supported and unsupported versions. Waits for S1 |
| 1.3 | Blocked | Implement `preview list` invocation per module and parse results into module, variant, file and FQN preview records. Waits for S1 and S2 |
| 1.4 | Blocked | Support app and library Android modules from the project model with the default variant; cover empty and partial-failure results. Waits for S1 and S2 |
| 1.5 | Blocked | Add unit tests with fake CLI output and failures, including version classification. Waits for S1 |

### CLI tools screen

| ID | Status | Task |
|----|--------|------|
| 2.1 | Done | Add the optional CLI check and per-OS install hints for the missing-CLI state, excluding it from required readiness checks |
| 2.2 | Done | Add the `CLI tools` dashboard tile after Sync for projects with Android modules, with key `c` and footer hint |
| 2.3 | Done | Implement the CLI tools screen for the not-found state: missing status, disabled `Screenshots` entry with reason, per-OS install hint and docs link, `R` recheck and `esc` back |
| 2.4 | Done | Add screen navigation state, key handling, footer hints, strings and styles; cover the missing-CLI slice with unit/UI tests using a fake environment |
| 2.5 | Blocked | Add the found and unsupported states: path, version, enabled `Screenshots` entry, unsupported reason and per-OS upgrade hint. Waits for S1 |

### Preview list

| ID | Status | Task |
|----|--------|------|
| 3.1 | Blocked | Run project-wide discovery as a cancellable task with per-module progress and streamed output. Waits for S1 and S2 |
| 3.2 | Blocked | Render the `module -> file -> preview` list with non-selectable headers, ordering and per-module errors. Waits for S1 and S2 |
| 3.3 | Blocked | Implement arrow navigation, `R` rescan, `esc` back, empty state and log access. Waits for S1 and S2 |
| 3.4 | Blocked | Cover discovery states, grouping, navigation and failures with UI tests. Waits for S1 and S2 |

### Render and open

| ID | Status | Task |
|----|--------|------|
| 4.1 | Blocked | Invoke `preview render` for the selected preview as a cancellable task with spinner and streamed output. Waits for S1 |
| 4.2 | Blocked | Write PNGs outside the project and open them with the OS viewer on success; report opener failures. Waits for S1 and S3 |
| 4.3 | Blocked | Preserve list selection and scroll after render, show status/errors and keep `esc` cancel on the list. Waits for S1 and S2 |
| 4.4 | Blocked | Cover render success, failure, cancellation and opener errors with unit/UI tests. Waits for S1 and S3 |
| 4.5 | Blocked | Implement preview cache paths under the user cache with temp fallback and project-root guard; detect generated files on list build and rescan. Waits for S1 and S3 |
| 4.6 | Blocked | Show `✓ generated`, add `o open` for cached PNGs without render, update the `enter regenerate` hint and cover missing/opener failures with unit/UI tests. Waits for 4.2 and 4.5 |

### Verification and docs

| ID | Status | Task |
|----|--------|------|
| 5.1 | Blocked | Verify the full flow manually in a real terminal on Android-only, multi-module and mixed Compose Multiplatform projects. Waits for S1 and S2 |
| 5.2 | Ready | Update [common.md](common.md), [roadmap.md](roadmap.md), [backlog.md](backlog.md) and the README as needed |
| 5.3 | Done | Run `go test ./...`, `go vet ./...` and `gofmt -l .` |

## Acceptance

- After the first Sync, a project with Android modules shows the `CLI tools`
  tile; desktop-only projects and projects before Sync do not.
- With Android CLI absent or unsupported, the CLI tools screen explains why
  `Screenshots` is unavailable and how to install or upgrade it; `esc` returns
  to the dashboard.
- With CLI available, `Screenshots` starts project-wide discovery across all
  Android application and library modules with module-count progress and
  cancellation.
- The list is grouped as `module -> file -> preview`; headers are not
  selectable and duplicate names across modules stay distinct.
- `enter` renders only the selected preview, opens the PNG in the system
  viewer, and returns to the same list position with the selection preserved.
- A generated preview shows `✓ generated`; `o` reopens its cached PNG without
  rendering, and `enter` re-renders and overwrites the same file.
- Rendering can be cancelled without leaving the list; failures show a reason
  and full log via `l`.
- No preview PNGs, CLI files or other artifacts are written inside the user's
  project.
- CLI availability never changes Sync, Build or Run readiness.
