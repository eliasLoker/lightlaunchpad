# ADB Tools

Plan for the `ADB tools` page with device and emulator screenshots through
`adb`, and for renaming `CLI tools` to `Android CLI`. Shared UI and interaction
rules live in [common.md](common.md); product scope lives in
[roadmap.md](roadmap.md); Compose preview screenshots live in
[screenshots.md](screenshots.md); deferred work lives in
[backlog.md](backlog.md).

## Goal

- Rename the dashboard `CLI tools` tile and footer hint to `Android CLI` so the
  section name matches its dependency on the Android CLI check. Its key `c`,
  screen, preview discovery and rendering stay unchanged.
- Add an `ADB tools` tile to the Project group after `Tests` and before
  `Android CLI`, opened with key `a` after the first Sync for projects with
  Android modules.
- The `ADB tools` screen mirrors the Android CLI screen: a bordered status card
  for `adb` and a Tools list whose first and only v1 tool is `Screenshots`.
- `Screenshots` captures the selected ready device or emulator with
  `adb -s <serial> exec-out screencap -p`, saves the PNG outside the project
  and opens its folder in the system file manager.
- Device screenshots depend only on `adb` and a ready device. They never check
  or require Android CLI and never affect Sync, Build or Run readiness.

## Scope boundaries

- Only device and emulator screenshots are added to `ADB tools`. Logcat, APK
  install, shell, reboot, screen recording and other adb commands are deferred.
- No screenshot history screen in v1: captures accumulate in a per-device cache
  folder that opens after a capture and can be reopened with `o`.
- The Compose preview flow and its cache are unchanged; only its section label
  changes from `CLI tools` to `Android CLI`.
- Desktop-only projects do not show `ADB tools` or `Android CLI`.

## Product flow

### Entry point

- Project group order: `Tests` (`T`), `ADB tools` (`a`), `Android CLI` (`c`).
- `ADB tools` appears after the first successful Sync when the project has at
  least one Android module, regardless of the selected target, with the same
  visibility as `Android CLI`.
- Tile label `ADB tools`, keycap `[A]`, subtitle `device screenshots`. Tile
  status reflects `adb` availability from the same environment detection used
  by Environment and Run; it never adds a separate readiness check.
- The footer includes the `a` key hint under the common footer rules. On the
  Tests page `a` still runs all suites of the active task.

### ADB tools screen

A framed page with the familiar header, body and footer, styled like the
Android CLI screen.

- The top block is a bordered status card for `adb`, with the tone following
  the status: found with version and path (`✓ adb found · <version> · <path>`),
  or not found (`✗ adb not found`). The missing state explains that `adb` is
  required for device screenshots and shows the install hint for the current OS
  with a link to the official Android docs.
- Entering the screen rechecks `adb` if it has not been checked in this
  session; `R` always forces a fresh check and refreshes devices and AVDs.
- Below is the Tools list. The first and only v1 tool is `Screenshots` with
  subtitle `device & emulator`, rendered with the same tile/compact button,
  hover, pressed and click states via mouse as the Android CLI tool list.
- `adb` found: `Screenshots` is enabled. Its status line mirrors Run: the
  resolved ready device (`● <name>`), `! choose device` when several ready
  devices exist without a valid selection, `! no ready device` when only
  unauthorized or offline devices or stopped AVDs exist, or `✗ no device` when
  no devices or AVDs exist.
- `adb` missing: `Screenshots` stays visible but disabled with the reason
  `adb is not installed`; the install hint and docs link from the status card
  are shown next to it instead of a silent dead key.
- Footer: `enter capture`, `o open folder`, `R refresh`, `esc back`.
- Capture tasks use the shared Output region and lifecycle; arrow, paging and
  home/end keys scroll Output, `l` opens the log full-screen and `esc` from it
  returns to the ADB tools screen.
- `esc` returns to the dashboard.

### Device selection

Device selection reuses Run's rules and state; there is no second device list
or device drawer on the ADB tools page.

- Ready, unauthorized and offline device states, AVD order, deduplication and
  refresh behavior follow [run.md](run.md).
- A single ready device resolves automatically. A manually remembered ready
  device from the dashboard device drawer stays selected across refreshes and
  is shared with Run, so choosing a device for one flow selects it for the
  other.
- The page never opens the device drawer and never starts or selects an AVD.
  `R` refreshes `adb`, devices and AVDs directly on the page.
- To choose among several devices or start an AVD, use the dashboard device
  list (`R` or Run from the dashboard) and reopen the ADB tools page with `a`.
  Selecting a device there never captures automatically.
- `enter` with a resolved ready device starts the capture immediately.
- `enter` and `o` without a resolved ready device (no ready device, or several
  ready devices without a valid selection) do nothing: no capture, drawer or
  folder open. The page explains the unresolved status and points to the
  dashboard device list and `R`.
- A device that disappears, becomes unauthorized or goes offline before
  capture leaves the page in the unresolved state; during capture it fails
  cleanly with the reason on the ADB tools page and refreshes the device list.

### Capture

- Runs `adb -s <serial> exec-out screencap -p` and writes raw stdout to a PNG
  file; no file is created on the device.
- The file is saved outside the project under the OS cache directory:
  `<cache>/lightlaunchpad/screenshots/<serial>/<YYYYMMDD-HHMMSS>.png`.
  The serial is sanitized for the filesystem, a same-second collision gets a
  numeric suffix, the directory is created lazily, and the file is written to
  a temporary path then renamed so partial files never appear.
- Capture is a normal cancellable task under the common execution rules:
  streamed Output, action keys locked, `esc` cancels the whole process group
  and removes the temporary file while keeping earlier screenshots. It is
  silent: no completion sound.
- Non-zero `adb` exit, empty output or output without the PNG signature fails
  cleanly with a short reason on the page and full detail in Output.
- On success the page reports `Screenshot saved · <file name>`, Output shows
  the command and the saved path, and the screenshots folder opens in the
  system file manager. An opener failure is shown on the page while the saved
  file stays intact.
- `o` opens the screenshots folder for the resolved ready device without
  running `adb`. When no screenshot exists yet the status explains that and
  points to `enter`.
- Screenshots are not pruned or deleted in v1.

## Technical design

- Add `internal/adbtools`, free of UI imports:
  - adb status probe (path, version, missing state, per-OS install hint and
    docs link metadata);
  - screenshot cache root, per-device directory and unique file name;
  - screenshot command construction and execution with binary stdout, stderr
    capture, PNG validation and process-group cancellation;
  - unit tests with fake `adb` scripts for success, errors, cancellation and
    cache naming.
- Reuse the existing device discovery, selection and dashboard device drawer
  from `internal/run` and `internal/ui`; extract or generalize the shared cache
  root and OS folder opener currently owned by the preview code instead of
  duplicating them.
- UI mirrors the Android CLI page: page state and routing from the `a` key,
  `text_adb.go` for strings, status card and tool button rendering, control IDs
  for mouse hover, press and click, footer hints and Output lifecycle.
- The Project group layout must fit three buttons: full layout gives Project
  all three columns instead of the previous two-column limit; mixed and compact
  modes keep group order and drop actions from the end when space runs out.
  Hidden actions keep their shortcuts.

## Tasks

Status is `Ready` (not started) or `Done`.

| ID | Status | Task |
|----|--------|------|
| 1.1 | Done | Rename `CLI tools` to `Android CLI` in UI labels, footer hints, tests and docs while keeping key `c`, the screen layout, the Android CLI check and the preview flow unchanged |
| 1.2 | Done | Add the `ADB tools` tile as the second Project action after `Tests` and before `Android CLI`, with key `a`, footer hint, visibility after the first Sync for Android projects, tile status from adb availability and updated full/mixed/compact Project layout for three buttons |
| 2.1 | Done | Add `internal/adbtools` adb status probing with path, version, missing state, install hint metadata and docs link, without UI imports |
| 2.2 | Done | Implement binary device screenshot execution, cache path and file naming outside the project, atomic write, PNG validation, cancellation cleanup and unit tests with fake adb scripts |
| 2.3 | Done | Implement the ADB tools page states: status card for found and missing adb, Tools list with the `Screenshots` tile, enabled and disabled reasons, install hint and docs link, footer hints and mouse controls |
| 3.1 | Done | Reuse the Run device selection state on the ADB tools page: resolved device display, shared remembered selection, unresolved-device explanations, `enter` capture when resolved, `R` refresh and device error handling |
| 3.2 | Done | Wire capture as a cancellable task with progress status, Output lifecycle, `l` log, cancellation, silent completion, saved file status, folder opening and `o` reopen folder |
| 3.3 | Done | Add UI and model tests for page routing, disabled states, device selection flows, capture success, failure and cancellation, folder opening failures and key handling |
| 4.1 | Done | Update `common.md`, `maintenance.md`, `roadmap.md`, `screenshots.md`, `templates.md`, `README.md` and `backlog.md` for the rename, the new Project action, the ADB tools page, key `a`, and deferred adb tools and screenshot pruning |
| 4.2 | Done | Verify the flow manually in a real terminal with a real device or emulator, missing adb on a restricted PATH, multiple devices and a stopped AVD, and confirm project files are untouched |
