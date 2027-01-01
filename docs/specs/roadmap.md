# Roadmap

Product scope of LightLaunchpad v1. Shared behavior and UI rules live in
[common.md](common.md); feature details live in [sync.md](sync.md),
[build.md](build.md), [run.md](run.md), [tests.md](tests.md),
[maintenance.md](maintenance.md), [templates.md](templates.md),
[screenshots.md](screenshots.md) and [adb-tools.md](adb-tools.md); deferred
work lives in [backlog.md](backlog.md).

## Current scope (v1)

LightLaunchpad is a terminal launchpad for Android and desktop projects: it
syncs, builds, installs and launches apps without opening Android Studio. The
v1 product is complete and consists of:

- **Single-frame dashboard** — framed screen with a centered brand header,
  action deck grouped into Target, Project and Maintenance rows (Sync, Build,
  Run and `Stop app` while a desktop app runs; Tests, ADB tools and Android
  CLI pages;
  Refresh dependencies and Stop Gradle daemon, both behind confirmation
  dialogs; three rows on wide terminals, column fallback on narrow ones),
  readiness telemetry strip, Output region and priority footer; target, device and
  Environment drawers in place of permanent panels; splash on launch; in-session
  memory of selections and last results.
- **Environment and project model** — startup detection of the project root,
  `gradlew`, JDK, SDK, `adb` and `emulator` with their sources and fix hints;
  readiness computed per action and target; Environment drawer with the checks
  relevant to the selected platform; target drawer listing discovered modules
  with kinds, paths, capabilities and targets: Android application variants,
  JVM/Compose desktop targets and both in one Compose Multiplatform module; kept
  separate from environment detection.
- **Project creation** — starting in an empty folder (nothing except `.git`
  and `.DS_Store`) opens a creation page instead of the dashboard blocker.
  It delegates to the Android CLI (`android create`): checks the CLI, lists
  templates, validates a folder-derived Name and Application ID form, streams
  creation output with cancellation, and hands off to the dashboard with
  `Project created` and the initial-sync state without auto-Sync. A non-empty
  folder without a settings file keeps the `Not an Android project` blocker.
  Details live in [templates.md](templates.md).
- **Sync** — one Gradle invocation driven by a generated init script for the
  selected target: configure the project, discover modules, discover variants
  and resolve Android or desktop dependencies; phase progress, per-target sync
  state, `Sync needed` after target changes and failure attribution; Refresh
  dependencies (`d`) with Gradle `--refresh-dependencies`; project files are
  never modified by Sync.
- **Build** — assemble the selected Android application module and variant
  with `./gradlew :<module>:assemble<Variant> --console=plain`, or compile the
  JVM artifact of a desktop target; output in the Output region, last outcome
  and duration per target in the Build tile and readiness; desktop targets do
  not require the Android SDK, `adb` or an emulator.
- **Run** — Android: device list streamed by `adb track-devices` with ready,
  `unauthorized` and `offline` states; device drawer with AVD list, starting a
  stopped AVD and waiting for boot; deduplication of running emulators against
  connected devices; refresh when the drawer opens, on manual `R` and after
  action completion; target revalidation before launch; single online device
  selected by default, manual selection kept across refreshes; install through
  `:<module>:install<Variant>` and launch via the resolved activity. Desktop:
  launch the selected target as a background `java` app session that leaves the
  screen usable, shows exit status and can be stopped with `esc` or the
  `Stop app` tile.
- **Tests** — a secondary `Tests` tile (`T`) after the first Sync opens a
  framed page with discovered host JVM Gradle test tasks, a tab per distinct
  task name with suite counts, a last-run summary, suites grouped by module
  and non-selectable module headers. `enter` runs the focused suite and `a`
  runs all suites on the active tab in module order, continuing
  after failures. Runs use the shared task pipeline with progress, streamed
  Output, cancellation, completion sounds and the shared Output lifecycle;
  `R` rescans test tasks without a new Sync and keeps matching session
  results. Discovery and run errors stay visible without hiding other modules.
  Details live in [tests.md](tests.md).
- **Output lifecycle** — hidden before the first task, compact after success,
  expanded while running and after failure or cancellation, full-screen on `l`;
  streaming, wrapping, auto-follow with scroll detachment, Gradle failure
  highlighting, and scroll preservation across drawers and full-screen.
- **Android CLI and Screenshots** — optional `Android CLI` (`c`) page after the
  first Sync for projects with Android modules, reporting Android CLI status
  with per-OS install or upgrade hints and docs link without affecting Sync,
  Build or Run readiness. `Screenshots` discovers Compose `@Preview` functions
  with `android preview list` per Android module into a
  `module -> file -> preview` list, renders only the selected preview with
  `android preview render` into a cache folder outside the project and opens
  that folder with all configuration PNGs in the system file manager;
  generated previews show `✓ generated` (with an image count when several
  configurations exist) and reopen with `o`. Details live in
  [screenshots.md](screenshots.md).
- **ADB tools and device screenshots** — optional `ADB tools` (`a`) page after
  the first Sync for projects with Android modules, reporting `adb` status with
  per-OS install hints and docs link without affecting Sync, Build or Run
  readiness. `Screenshots` captures the resolved ready device or emulator with
  `adb -s <serial> exec-out screencap -p` and saves a PNG outside the project in
  a per-device cache folder, opening the folder on success; `o` reopens it.
  Device selection reuses Run's state and rules without opening the device
  drawer or starting an AVD from the page. Captures are cancellable, silent
  tasks with shared Output. Details live in [adb-tools.md](adb-tools.md).
- **Update check** — release builds check the latest GitHub release once at
  session start, show an `↑ vX.Y.Z` header badge and a `u copy update` footer
  hint, and copy the installer command to the clipboard; the command is also
  printed to Output, revealing it when hidden or compact. No automatic download
  or install, no cache and silent failure; dev builds skip the check. Details
  live in [update.md](update.md).
- **Execution model** — one task at a time with action keys locked while it
  runs; streamed output and cancellation of the whole process group; short
  failure reasons in readiness for the selected target with the full log and
  Gradle `What went wrong` in Output; no config file and no implicit project
  changes. Project creation in an empty folder is the explicit exception: it
  writes to the working folder only after an explicit submit in the form and
  delegates to the Android CLI.
