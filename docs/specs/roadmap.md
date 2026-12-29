# Roadmap

Global work plan for LightLaunchpad. Shared behavior and UI rules live in
[common.md](common.md); the full Sync feature lives in [sync.md](sync.md); this
document covers what to build and in which order.

## Why Sync, then Build, then Run

Each milestone adds external surface:

- **Sync** needs only Gradle and the toolchain checks, yet exercises the entire
  vertical slice: dashboard shell, focus, process streaming, cancellation, error
  presentation, environment detection, and the project model with module and
  variant discovery plus dependency resolution for the selected target.
- **Build** reuses the process runner and the discovered target.
- **Run** adds `adb`, device events, AVD startup, install and launch, which is the
  largest and least predictable part.

## Milestone 1 — Dashboard shell and basic Sync

Status: complete. Dashboard shell, environment detection, the process runner and
the initial Sync action are implemented. The Sync action is superseded by
Milestone 2.

Deliverables:

- Persistent dashboard: header, Run/Build/Sync panels, Output panel, contextual
  footer with key hints, focus and selection model, resizing.
- Environment detection: project root, `gradlew`, JDK, SDK, `adb`, `emulator`
  following the resolution order in `common.md`. Readiness is computed per action.
- Unified process runner: start in a `tea.Cmd`, stream output lines as messages,
  cancel by killing the process group.
- Initial Sync action: `./gradlew help --console=plain`. Output streams to the
  Output panel, and the Sync checklist shows the result.
- Task state machine: single running task, action keys locked, `q` ignored while
  running, `esc` cancels, short failure reason in the panel, full log in Output.
- Session memory of the last result per action.

Acceptance:

- Running in an Android project root shows all environment checks with their
  sources; running outside shows a clear "not an Android project" state.
- Missing tools are reported where they are needed, with a fix hint.
- Sync streams output live, can be cancelled mid-run with no orphan processes,
  and surfaces Gradle's `What went wrong` on failure.

## Milestone 2 — Full Sync

Status: complete. Project model, sync engine, Sync UI and edge cases are
implemented. Spec: [sync.md](sync.md).

Deliverables:

- Project model: all modules with kind and capabilities, Android application
  variants; `Environment` detection is separate from `ProjectModel`.
- Full Sync action for the selected target: configure the project, discover
  modules and variants, resolve the selected variant's compile and runtime
  classpaths. Runs as one Gradle invocation driven by a generated init script;
  project files are not modified.
- Context bar under the header: module and variant selectors, Setup summary;
  selected variant remembered per module for the session.
- Setup view (`e`): environment checklist moved out of the Sync panel, plus the
  discovered module table.
- Sync panel: phase progress, per-target sync state, `Sync needed` after a
  target switch, failure attributed to a phase.
- Build and Run panels show the selected target instead of owning variant
  storage; their actions stay placeholders.
- Update `common.md`, `sync.md` and `roadmap.md` alongside behavior.

Subtasks:

1. **Project model and sync engine** — done. Domain types (`Module`, `Kind`,
   `Variant`, capabilities), split `Environment` from `ProjectModel`, embedded
   init script for discovery and resolution, structured phase markers,
   selection defaults, unit tests. No UI changes.
2. **Sync UI** — done. Context bar, Setup view, phase-based Sync panel,
   per-target sync state, Build/Run placeholders adapted to the shared target,
   spec updates.
3. **Edge cases** — done. Multiple Android apps, flavors, refined desktop
   detection (including Android KMP libraries and Compose Desktop applications),
   responsive narrow-terminal rendering, cancellation coverage for each phase.

Acceptance:

- In a multi-module Android project the context bar shows the module and its
  variants; Setup lists environment checks and all modules with kinds.
- Sync of the selected target resolves its dependencies, streams output,
  cancels cleanly, and reports the failing phase with the log in Output.
- A second Android app module is not resolved while syncing the first one.
- Switching module or variant shows the correct per-target status and
  `Sync needed` for targets not synced in this session.
- A project with a desktop module lists it in Setup and explains on selection
  that it is not supported yet.
- No project files are created or modified by Sync.

## Milestone 3 — Build

Status: complete. Spec: [build.md](build.md).

Deliverables:

- Build action for the selected target:
  `./gradlew :<module>:assemble<Variant> --console=plain`; output in the Output
  panel, last outcome and duration in the Build panel.
- Build preconditions use the discovered Android application module and variant.

Acceptance:

- Build works for the default `app` module and for a project with a differently
  named application module, using the target selected in the context bar.
- A failed build keeps the dashboard usable and points to the error in Output.

## Milestone 4 — Run

Status: complete. Device tracking, AVD startup, install and launch are
implemented. Spec: [run.md](run.md).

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
- Install and launch: `:<module>:install<Variant>`, `applicationId` from
  `build/outputs/apk/.../output-metadata.json`, launch component from
  `cmd package resolve-activity --brief`, then `am start`.

Acceptance:

- Plugging/unplugging a device or accepting the debugging prompt updates the list
  without user action.
- Run launches on a connected device and on an AVD started from the app.
- Cancellation and failures follow the same rules as Build and Sync.

## Deferred

- Desktop module launch support.
- Syncing all launchable modules at once (full Sync resolves only the selected
  target).
- Android Studio bundled JBR as a JDK fallback.
- Mouse support.
- Looking for `settings.gradle` in parent directories.
