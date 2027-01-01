# Sync Specification

Feature spec for the full Sync action. Shared UI and interaction rules live in
[common.md](common.md); product scope lives in [roadmap.md](roadmap.md);
deferred work lives in [backlog.md](backlog.md).

## Scope

- Sync is the first stage of the pipeline and operates on the selected launch
  target.
- It replaces `./gradlew help --console=plain` with a full project sync:
  configure the build, discover modules and variants, resolve dependencies for
  the selected target.
- Only one target is synced at a time. Other modules and variants are not
  resolved.
- Sync works for Android and desktop targets. Desktop targets resolve their JVM
  classpaths without requiring the Android SDK, `adb` or an emulator.
- No project files are modified and no config file is added. The Gradle init
  script used for sync lives in a temporary directory and is removed after the
  run. Discovered state and sync results are kept in session only.

## Concepts

| Term | Meaning |
|------|---------|
| Module | A Gradle project with a path, name, kind and capabilities. |
| Kind | `AndroidApp`, `AndroidLibrary`, `AndroidDynamicFeature`, `DesktopApp`, `ComposeMultiplatform` or `Other`, inferred from applied plugins. |
| Launchable | A module that can be selected as a launch target: `AndroidApp`, `DesktopApp` or `ComposeMultiplatform`. |
| Platform | `Android` or `Desktop`. |
| Variant | A build variant of an Android target (`Debug`, `Release`, flavors). Empty for Desktop. |
| Target | The selected launchable module plus its platform and Android variant: `(module, platform, variant)`. |

- Modules of every kind are part of the project model and are shown in the
  target drawer.
- Library modules are never selectable as a target. They are included
  transitively when the selected Android variant is resolved.
- Android KMP library modules count as `AndroidLibrary`. A desktop target
  requires a JVM application or a configured Compose Desktop application;
  applying a Compose or multiplatform plugin alone does not make a module
  desktop. A module with both an Android application and a desktop target is
  `ComposeMultiplatform` and exposes both platforms.

## Selection and session state

- The selected target is shown as a chip in the header (`<module> · <target>`)
  once it is discovered and valid. The target drawer (`t`) lists every module
  and its launchable targets; selection rules live below.
- Before the first successful discovery the target is provisional: module
  `app`, `Android` platform, variant `Debug`. The action bar shows only Sync and
  readiness explains that an initial sync is needed to analyze the project and
  find modules and targets.
- After discovery the previous selection is kept when the target still exists.
  Otherwise prefer `app` when it is launchable, then the only launchable module,
  then the first launchable module by path. For a module's target prefer the
  remembered platform and variant, then `Android Debug` when present, then
  `Desktop`, then the first discovered variant.
- The selected target is remembered per module for the session, including the
  chosen platform. Opening the target drawer puts the cursor on the selected
  target when it is selectable, otherwise on the first selectable entry.
- Sync status is stored per target: idle, running, success with duration, or
  failure with a short reason. A target without a successful sync in this
  session is shown as `Sync needed`.
- Sync is not a hard gate for Build and Run: those actions may resolve
  dependencies themselves later.
- Refresh dependencies (`d`) asks for confirmation in an in-frame dialog that
  names the selected target and all risks (network access, duration, dynamic
  and changing versions, unchanged project files, partial cache refresh on
  cancel) before it starts
  ([maintenance.md](maintenance.md)). Confirming runs the same pipeline for the
  selected target with Gradle `--refresh-dependencies`, so changing and dynamic
  dependency versions are re-resolved instead of served from Gradle's cache. It
  uses the same preconditions, phases, output and cancellation as Sync; success
  is shown as `Dependencies refreshed · <duration>` in its own result, separate
  from Sync's. Other targets keep their session state.
- Successful and failed Sync or Refresh play the corresponding completion
  sound; cancellation is silent. See [common.md](common.md).

## Sync phases

Sync runs as one Gradle invocation driven by a generated init script. The
script emits structured phase markers; the tool consumes them and never shows
them in Output. Regular Gradle output still streams into Output.

1. **Configure project** — Gradle evaluates settings and configures the build.
2. **Discover modules** — all modules with their kind.
3. **Discover variants** — Android variants of every Android application and mixed module.
4. **Resolve dependencies** — the selected target's compile and runtime
   classpaths: Android variant configurations for Android targets, or the JVM
   runtime classpath of the desktop application (including Compose Desktop).
   Test configurations are excluded. Artifacts are actually resolved, not only
   metadata. Library modules are included transitively.

- Each phase shows pending, running, done or failed in readiness: while running,
  the current phase appears next to the action tag and elapsed time; a failure
  attaches to the phase that failed.
- A short failure reason appears in readiness and on the Sync tile, and the full
  log stays in Output, including Gradle's `What went wrong`.
- Cancelling kills the process group so no Gradle child processes survive.
- After discovery the variant list and target drawer update from Gradle. If the
  selected target no longer exists, selection falls back using the rule above.
- If the project has no launchable module, Sync reports an explicit
  `No launchable targets discovered` state with a fix instead of starting
  dependency resolution. The full action set stays available after a discovery
  that failed in a later phase.

## Screen

```
╭──────────────────────────────────────────────────────────────────────────────╮
│                            ╲▄▄▄╱  LightLaunchpad                             │
│                            ▐● ●▌  v0.3.2                                     │
│                            ▀▀▀▀▀  ~/projects/app                             │
│                                 :app · Debug ▾                               │
│   ╭─────────────╮  ╭─────────────╮  ╭─────────────╮  ╭─────────────────────╮ │
│   │  S  SYNC    │  │  B  BUILD   │  │  R  RUN     │  │  D  REFRESH         │ │
│   │ resolve deps│  │ assemble app│  │ launch app  │  │ re-resolve deps     │ │
│   │ ✓ synced    │  │ ○ not built │  │ ● Pixel 8   │  │ ○ not refreshed     │ │
│   ╰─────────────╯  ╰─────────────╯  ╰─────────────╯  ╰─────────────────────╯ │
│   ● SYNC synced 1.5s   ! BUILD not built   ● RUN Pixel 8                     │
├─ Output ─────────────────────────────────────────────────────────────────────┤
│   $ ./gradlew llpSync --console=plain                                        │
│   BUILD SUCCESSFUL in 1s                                                     │
╰──────────────────────────────────────────────────────────────────────────────╯
```

### Readiness

- Summarizes Sync, Build and Run state for the selected target in one line, with
  failure details and the first active blocker underneath.
- While Sync or Refresh runs, it shows the spinner, action tag, current phase and
  elapsed time.
- On failure the short reason appears as `Sync: <reason>` or
  `Refresh: <reason>`, and the failure is also shown on the corresponding tile.

### Target drawer

- Opened and closed by `t`, replacing the action bar and readiness area; Output
  stays visible below. Title is `Targets`.
- Lists every module in project order: non-launchable modules stay visible as
  `<module> (<Kind>) · not launchable` and cannot be selected; launchable
  targets appear per target as
  `<module> [(<name>)] (<Kind>) · <target> · <status>` with status `Synced`,
  `Failed`, `Canceled`, `Running…`, `Refreshed` or `Sync needed`.
- `<module>` is the Gradle path; the module name is appended when it differs
  from the path and its last segment. The selected target is marked `●`, the
  cursor `›`; `↑`/`↓`/`PgUp`/`PgDn`/`Home`/`End` move the cursor, `enter`
  selects a launchable target, closes the drawer and refreshes readiness.
- The list shows up to six rows at a time (fewer when height is constrained)
  and scrolls with `▲`/`▼` markers.
- Before discovery `t` shows a blocker explaining that there are no targets to
  choose and pointing to Sync.

### Environment

- Opened by `e` in place over readiness, keeping the action bar and Output; see
  [common.md](common.md) for the checklist contents. `R` re-runs the cheap
  environment checks and `e`/`esc` closes it.
- Checks relevant to the selected platform are shown; before discovery the
  platform-neutral Gradle checks are shown.

## Preconditions

| Requirement                   | Sync | Build | Run |
|-------------------------------|:----:|:-----:|:---:|
| Project root                  |  yes |  yes  | yes |
| `gradlew`, JDK                |  yes |  yes  | yes |
| Android SDK (Android targets) |  yes |  yes  | yes |
| Android app module + variant  |  no  |  yes  | yes |
| Desktop target                |  no  |  yes  | yes |
| `adb` (Android targets)       |  no  |  no   | yes |
| device or AVD (Android only)  |  no  |  no   | yes |

- Sync itself discovers modules and variants when they are not known yet, then
  resolves the selected target if there is one.
- Unavailable actions still point to the missing requirement and its fix.
- Startup checks stay cheap filesystem and `PATH` lookups; discovery and
  resolution happen only inside Sync.

## Architecture notes

- Split environment detection from the project model: `Environment` for tools
  and the project root, `ProjectModel` with modules, kinds and targets.
- The sync engine (init script, phase markers, dependency resolution) lives in
  a domain package free of UI imports and is unit-testable.
- The Gradle invocation disables the configuration cache and parallel project
  execution so projects that enable either still run the generated sync task.
- Side effects still go through `tea.Cmd` and messages; one task at a time.
- Build and Run read the shared target selection; Build is wired in
  [build.md](build.md), Run in [run.md](run.md).

## Acceptance

- In a multi-module Android project the target drawer shows module paths, kinds
  and every variant with its sync status, and Environment lists checks with
  sources and fixes.
- Sync of the selected target resolves its dependencies, streams output,
  cancels cleanly, and reports the failing phase with the log in Output.
- `d` runs the selected target's sync with `--refresh-dependencies`, shows
  `Dependencies refreshed · <duration>`, and is a visible action tile.
- A second Android app module is not resolved while syncing the first one.
- Switching module or variant shows the correct per-target status and
  `Sync needed` for targets not synced in this session.
- A project with a desktop module lists it in the target drawer and can sync it
  without Android SDK, `adb`, a device or an AVD.
- No project files are created or modified by Sync.
