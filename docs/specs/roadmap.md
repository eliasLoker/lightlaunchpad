# Roadmap

Global work plan for LightLaunchpad. Shared behavior and UI rules live in
[common.md](common.md); this document covers what to build and in which order.

## Why Sync, then Build, then Run

Each milestone adds external surface:

- **Sync** needs only Gradle and the toolchain checks, yet exercises the entire
  vertical slice: dashboard shell, focus, process streaming, cancellation, error
  presentation, environment detection.
- **Build** reuses the process runner and adds application module discovery and
  variants.
- **Run** adds `adb`, device events, AVD startup, install and launch, which is the
  largest and least predictable part.

## Milestone 1 — Dashboard shell and Sync

Status: the dashboard shell (splash, panels, focus, footer, placeholders) is done.
Environment detection, the process runner and the Sync action are pending.

Deliverables:

- Persistent dashboard: header, Run/Build/Sync panels, Output panel, contextual
  footer with key hints, focus and selection model, resizing.
- Environment detection: project root, `gradlew`, JDK, SDK, `adb`, `emulator`
  following the resolution order in `common.md`. Readiness is computed per action.
- Unified process runner: start in a `tea.Cmd`, stream output lines as messages,
  cancel by killing the process group.
- Sync action: `./gradlew help --console=plain` (configures the project and
  validates scripts, SDK and JDK; it does not resolve all dependencies). Output
  streams to the Output panel, and the Sync checklist shows the result.
- Task state machine: single running task, action keys locked, `q` ignored while
  running, `esc` cancels, short failure reason in the panel, full log in Output.
- Session memory of the last result per action.

Acceptance:

- Running in an Android project root shows all environment checks with their
  sources; running outside shows a clear "not an Android project" state.
- Missing tools are reported where they are needed, with a fix hint.
- Sync streams output live, can be cancelled mid-run with no orphan processes,
  and surfaces Gradle's `What went wrong` on failure.

## Milestone 2 — Build

Deliverables:

- Application module discovery from the Gradle project settings. When ambiguous,
  show the list of candidate modules.
- Variant selection. v1 exposes only Debug; the panel holds a list so more variants
  can be added once variant discovery is prototyped (see Deferred).
- Build action: `./gradlew :<module>:assembleDebug --console=plain`, output in the
  Output panel, last outcome and duration in the Build panel.

Acceptance:

- Build works for the default `app` module and for a project with a differently
  named single application module.
- A failed build keeps the dashboard usable and points to the error in Output.

## Milestone 3 — Run

Deliverables:

- Device list fed by a long-lived `adb track-devices` process: instant updates for
  connect, disconnect and state changes. No periodic polling.
- Device states rendered explicitly: ready, `unauthorized` (with a hint to accept
  the debugging prompt), `offline`.
- Refresh triggers besides the stream: focusing the Run panel, manual `R`, and
  completion of any run/start action.
- AVD list from `emulator -list-avds` / AVD files, refreshed on focus and `R`.
  Starting the selected AVD from the panel, waiting for boot
  (`sys.boot_completed`), and deduplicating running emulators against connected
  devices via `adb -s <serial> emu avd name`.
- Target revalidation before launch; a vanished device fails cleanly into Output.
- With exactly one online device it is selected by default, so `r` launches
  immediately.
- Install and launch: `:app:installDebug`, `applicationId` from
  `build/outputs/apk/debug/output-metadata.json`, launch component from
  `cmd package resolve-activity --brief`, then `am start`.

Acceptance:

- Plugging/unplugging a device or accepting the debugging prompt updates the list
  without user action.
- Run launches on a connected device and on an AVD started from the app.
- Cancellation and failures follow the same rules as Build and Sync.

## Deferred

- Variant discovery beyond Debug (e.g. from `:app:tasks --all`), cached per session
  after Sync.
- Full dependency resolution in Sync; current Sync only configures the project.
- Android Studio bundled JBR as a JDK fallback.
- Mouse support.
- Looking for `settings.gradle` in parent directories.
