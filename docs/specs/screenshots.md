# Screenshots via Android CLI

Plan for an Android CLI screen and project-wide Compose preview screenshots
rendered with the `android` CLI (Android CLI), without a device or Android
Studio. Shared behavior and UI rules live in [common.md](common.md); product
scope lives in [roadmap.md](roadmap.md); deferred work lives in
[backlog.md](backlog.md); device and emulator screenshots through `adb` live in
[adb-tools.md](adb-tools.md).

## Goal

After the first Sync, a project-level `Android CLI` entry opens a screen where
the user can check whether Android CLI is available and render Compose
`@Preview` functions to PNG files and open the preview folder in the system
file manager.

Rules:

- Previews are discovered and rendered only by the `android` CLI; the app does
  not parse Kotlin files itself.
- No bulk rendering: only the selected preview is rendered.
- Project files are never modified. Generated PNGs live outside the project
  and remain available for reopening after they are rendered.
- The CLI check is optional and never blocks Sync, Build or Run.

## Product flow

### Entry point

- The dashboard shows a secondary `Android CLI` tile in the action bar (key `c`)
  after the initial Sync has discovered the project and the project has at
  least one Android module. It stays available regardless of the selected
  target, including when a desktop target is selected.
- Desktop-only projects and projects before the first Sync do not show the
  tile.
- The footer includes the `c` key hint under the common footer rules.

### Android CLI screen

A new framed screen with the familiar header, body and footer:

- The top block reports the Android CLI status: found with path and version, or
  not found. `R` rechecks the CLI status.
- Below is the list of Android CLI tools; the first and only v1 tool is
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
  sequentially, using the module's default variant (normally debug) as
  `:module@variant`, because Android CLI defaults to a plain `debug` variant
  that does not exist in flavored projects. This includes application and
  library Android modules. Rendering reuses the same `:module@variant`
  reference.
- Discovery is a normal task: streamed output, action keys locked, `esc`
  cancels the whole process group and returns to the Android CLI screen.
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
- A preview with PNG files already present in the cache shows a `✓ generated`
  marker; when the function has several configuration images the marker shows
  the count, `✓ generated · 3`. Generated state is checked when the list is
  built and after `R`.
- Cached images are not shown as separate entries: they appear on their preview
  rows, and stale files that no longer match a discovered preview are ignored
  in v1.
- Footer: `up/down` select, `enter` render and open, `o` open generated,
  `R` rescan, `esc` back to Android CLI, `l` log. On a generated row the render
  hint reads `enter regenerate`.
- `o` opens the cached preview folder for the selected preview without running
  the CLI. If the preview has no generated PNG, the status line explains that
  and points to `enter`; an opener failure shows the reason on the list.
- `R` restarts discovery, discards the current results and resets the cursor
  to the first preview when the new list is ready.
- `esc` returns to the Android CLI screen.

### Render and open

- `enter` on a selected preview runs
  `android preview render <target> --fqn=<fqn> --output=<dir>/<PreviewName>.png`
  for that preview only; the file base makes Android CLI write flat
  `<PreviewName>.png` or `<PreviewName>_0.png`, `<PreviewName>_1.png`, ... files
  in the preview folder instead of nested package directories.
- Rendering is a normal task with a spinner and streamed output; `esc`
  cancels it and stays on the preview list. Only one task runs at a time under
  the common execution rules.
- Every `enter` renders the preview fresh; cached images are never used to skip
  rendering. All configuration PNGs are written to the preview cache folder
  outside the project and overwritten at the same paths on the next render of
  the same preview. A separate regenerate action is not needed: on a generated
  row `enter` is regenerate and open. Old files are not deleted before
  rendering, so a failed render leaves the previous images intact; after a
  successful render PNGs that are not part of the new results are pruned.
- `o` on a generated preview opens its cached preview folder without
  rendering. After a successful render the row switches to `✓ generated`
  (or `✓ generated · N` for several configuration images) and its footer hint
  changes to `enter regenerate`.
- On success the preview folder is opened in the system file manager (`open`
  on macOS, `xdg-open` on Linux, `explorer` on Windows). Opening is detached
  from the TUI process and does not block it, so all configuration PNGs are
  visible and selectable without mapping them back to preview ids.
- After the render command completes the screen remains on the preview list
  with the same selection and scroll position; a status line reports that the
  folder was opened.
- A render failure or an opener failure keeps the user on the list, shows the
  failure reason and points to `l` for the full log.
- `esc` from the list returns to the Android CLI screen; `esc` from Android CLI
  returns to the dashboard with its previous state preserved.

## Technical design

- New domain package `internal/androidcli` (or equivalent), free of UI imports:
  CLI detection (path, version, supported status), preview listing, render
  invocation, output parsing, OS opener selection and PNG cache paths.
- Environment check for the CLI is separate from the required project checks:
  it must not affect `SyncReady`, `FailedChecks`, readiness or blockers for
  Sync, Build and Run.
- UI adds an Android CLI screen and a previews screen as page-level states, not
  drawers, with their own key handling, footer hints and strings in a new
  `text_cli.go`; styles live in `theme.go`.
- Discovery and render reuse the shared `runner` and task pipeline (streaming,
  process-group cancellation, one task at a time, Output lifecycle).
- The list screen keeps per-module scan results and per-preview render state;
  navigation and selection are preserved across the render task.
- Preview cache root is `os.UserCacheDir()/lightlaunchpad/previews/`, with a
  fallback to `os.TempDir()` when the user cache directory is unavailable.
- Each source file gets one readable folder:
  `<previews>/<project-name>-<hash8>/<module>-<variant>/<File.kt>/`. All
  previews of that file share it; project and module segments prevent
  collisions between identical file or preview names in different modules or
  projects, and segments are sanitized so paths stay safe with spaces or
  special characters. Render output uses a sanitized preview name as the file
  base so the folder contains flat readable PNG names
  (`<PreviewName>.png` or `<PreviewName>_0.png`, ...); other previews in the
  same file are left untouched.
- The cache path is never inside the project root. If a resolved cache path
  would fall under the project directory, rendering uses the temporary fallback
  directory instead.
- Generated state is per preview and is derived from that preview's PNG files
  in the shared file folder (`<PreviewName>.png` and numbered configuration
  files) on list build or rescan; the cache is not used as a render-skip
  cache.

## Spikes

Spikes S1–S3 are required only for tasks that execute the real Android CLI
or depend on its output. The missing-CLI slice (detection without a version
check, dashboard tile, Android CLI screen in the not-found state) is implemented
and tested with a fake environment first and does not wait for S1. Once the
Android CLI is installed, the spikes unblock the rest.

| ID | Status | Spike |
|----|--------|-------|
| S1 | Done | Install the current Android CLI and inspect `--version`, `preview list`, `preview render` and `preview release`: flags, output format, file paths, machine-readable options, exit codes and version requirements |
| S2 | Done | Run discovery and render on a real multi-module project (app, library, flavors, Compose Multiplatform, duplicate preview/file names, no-preview module, failing module): verify variant syntax, timing, partial failures, whether list builds, and that project files are untouched. Verified on a copy of CommandsBox; findings below |
| S3 | Done (macOS) | Verify the system-opener behavior and generated PNG paths on supported platforms, including spaces in paths and viewer reuse when a file is overwritten. macOS verified; Linux verification deferred to non-blocking task 5.4 |

Spike findings must be recorded in this document or in the tasks below before
the affected implementation task is marked `Done`.

### Spike findings

S1 was run with Android CLI `1.1.17205650` on macOS arm64.

- `android --version` prints the bare version on stdout (`1.1.17205650`); the
  Terms of Service and metrics banner appears only on the first run after
  unpacking. `--no-metrics` is accepted before the subcommand; all calls pass
  it. Preview support starts at 1.1 (major > 1 or 1.1 and newer); unreadable
  or older versions are `unsupported`.
- `android preview list` supports `-f/--format=text|json` and `--all`.
  `android preview render` supports repeated `--fqn`, `-f json`, and
  `-o/--output` as a directory or file base; it has no `--all`.
  `android preview release` only frees preview-engine resources and is not
  used.
- JSON shapes: list is
  `{success, globalError, previews:[{methodFqn, previewParams}]}`; render is
  `{success, results:[{previewId, methodFqn, imagePath}]}`. One FQN can
  produce several images, one per preview configuration; the list has one row
  per FQN, the cache keeps all images in the preview folder, the row shows the
  image count and opening reveals the whole folder instead of mapping images
  back to preview configurations.
- List JSON has no source file or module. The file label is derived from the
  FQN class segment (`HomeKt` -> `Home.kt`); duplicate FQN entries are
  collapsed in first-seen order.
- Reference syntax is the Gradle module target (`:app-android` or
  `:app@freeDebug`). Without `@variant` Android CLI assumes `debug`, which
  fails in projects with product flavors; both list and render pass the
  module's variant. Without `--all` a module lists only its own previews; a
  preview discovered through an app target with `--all` can be rendered through
  that app target even when its code lives in a dependent module.
- Failures use stderr (`error: ...`) with exit code 1 and, for JSON commands,
  `success: false` with `globalError`.
- `preview render -o <dir>` writes nested package paths; `-o <dir>/<file>`
  writes flat `<file>.png` (single configuration) or `<file>_0.png`,
  `<file>_1.png`, ... per configuration. The app passes a per-preview file
  base and opens the containing folder.

S2 was run on a copy of `~/StudioProjects/CommandsBox` (Compose Multiplatform:
`:app-android` plus KMP libraries), without modifying the original:

- `:app-android --all` returns previews from dependent common modules. Library
  modules with `com.android.kotlin.multiplatform.library` fail `preview list`
  (`generateDebugComposePreviewRunfiles`): Android CLI accepts only
  `com.android.application` and `com.android.library`.
- Discovery therefore passes `--all` for Android application and Compose
  Multiplatform app modules, scans libraries without it, and removes previews
  from an app result when a successfully scanned library owns the same FQN.
  Unsupported library modules stay visible with their error; their previews
  remain grouped under the app module and still render through the app target.
- Only `build/` and `.gradle/` caches changed; source files stayed untouched.
- The full flow (Sync -> `c` -> `enter` discovery -> `enter` render ->
  `✓ generated` -> `o` cached folder open -> `esc` back) passed in a real pty
  on the CommandsBox copy; the rendered preview folder contained the flat
  configuration PNGs and stale nested files were pruned after success.

S3:

- macOS `open` returns in about 0.14 s, works with spaces in the path and when
  reopening an overwritten file or folder; the opener is started detached.
  Linux (`xdg-open`) and Windows (`explorer`) folder opener command selection is
  unit-tested; Linux manual verification is deferred to non-blocking task 5.4.


## Tasks

Status is one of `Ready`, `In progress`, `Blocked` or `Done`.

The v1 screenshot flow is complete: tasks 1.1-5.3 are `Done`. Linux opener
verification was moved out of S3 to non-blocking task 5.4 at the end of the
list; S3 was verified on macOS.

### Discovery and parsing

| ID | Status | Task |
|----|--------|------|
| 1.1 | Done | Add `internal/androidcli` detection for the missing-CLI state: look up `android` on `PATH` and return a not-found result when absent, without executing it |
| 1.2 | Done | Read `android --version` and classify supported and unsupported versions |
| 1.3 | Done | Implement `preview list` invocation per module and parse results into module, variant, file and FQN preview records |
| 1.4 | Done | Support app and library Android modules from the project model with the default variant; cover empty and partial-failure results |
| 1.5 | Done | Add unit tests with fake CLI output and failures, including version classification |

### Android CLI screen

| ID | Status | Task |
|----|--------|------|
| 2.1 | Done | Add the optional CLI check and per-OS install hints for the missing-CLI state, excluding it from required readiness checks |
| 2.2 | Done | Add the `Android CLI` dashboard tile after Sync for projects with Android modules, with key `c` and footer hint |
| 2.3 | Done | Implement the Android CLI screen for the not-found state: missing status, disabled `Screenshots` entry with reason, per-OS install hint and docs link, `R` recheck and `esc` back |
| 2.4 | Done | Add screen navigation state, key handling, footer hints, strings and styles; cover the missing-CLI slice with unit/UI tests using a fake environment |
| 2.5 | Done | Add the found and unsupported states: path, version, enabled `Screenshots` entry, unsupported reason and per-OS upgrade hint |

### Preview list

| ID | Status | Task |
|----|--------|------|
| 3.1 | Done | Run project-wide discovery as a cancellable task with per-module progress and streamed output |
| 3.2 | Done | Render the `module -> file -> preview` list with non-selectable headers, ordering and per-module errors |
| 3.3 | Done | Implement arrow navigation, `R` rescan, `esc` back, empty state and log access |
| 3.4 | Done | Cover discovery states, grouping, navigation and failures with UI tests |

### Render and open

| ID | Status | Task |
|----|--------|------|
| 4.1 | Done | Invoke `preview render` for the selected preview as a cancellable task with spinner and streamed output |
| 4.2 | Done | Write PNGs outside the project and open the preview folder in the OS file manager on success; report opener failures |
| 4.3 | Done | Preserve list selection and scroll after render, show status/errors and keep `esc` cancel on the list |
| 4.4 | Done | Cover render success, failure, cancellation and opener errors with unit/UI tests |
| 4.5 | Done | Implement preview cache paths under the user cache with temp fallback and project-root guard; detect generated files on list build and rescan |
| 4.6 | Done | Show `✓ generated` with configuration count, add `o open` for the cached preview folder without render, update the `enter regenerate` hint and cover missing/opener failures with unit/UI tests |

### Verification and docs

| ID | Status | Task |
|----|--------|------|
| 5.1 | Done | Verify the full flow manually in a real terminal on Android-only, multi-module and mixed Compose Multiplatform projects |
| 5.2 | Done | Update [common.md](common.md), [roadmap.md](roadmap.md), [backlog.md](backlog.md) and the README as needed |
| 5.3 | Done | Run `go test ./...`, `go vet ./...` and `gofmt -l .` |
| 5.4 | Blocked | Verify the folder opener (`xdg-open`) and generated PNG paths on Linux (non-blocking, deferred; waits for a Linux machine) |

## Acceptance

- After the first Sync, a project with Android modules shows the `Android CLI`
  tile; desktop-only projects and projects before Sync do not.
- With Android CLI absent or unsupported, the Android CLI screen explains why
  `Screenshots` is unavailable and how to install or upgrade it; `esc` returns
  to the dashboard.
- With CLI available, `Screenshots` starts project-wide discovery across all
  Android application and library modules with module-count progress and
  cancellation.
- The list is grouped as `module -> file -> preview`; headers are not
  selectable and duplicate names across modules stay distinct.
- `enter` renders only the selected preview, opens its preview folder in the
  system file manager with all configuration PNGs, and returns to the same
  list position with the selection preserved.
- A generated preview shows `✓ generated` (with a count when it has several
  configuration images); `o` reopens its cached preview folder without
  rendering, and `enter` re-renders and overwrites the same files, pruning
  stale ones.
- Rendering can be cancelled without leaving the list; failures show a reason
  and full log via `l`.
- No preview PNGs, CLI files or other artifacts are written inside the user's
  project.
- CLI availability never changes Sync, Build or Run readiness.
