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

- Modules of every kind are part of the project model and are shown in Setup.
- Library modules are never selectable as a target. They are included
  transitively when the selected Android variant is resolved.
- Android KMP library modules count as `AndroidLibrary`. A desktop target
  requires a JVM application or a configured Compose Desktop application;
  applying a Compose or multiplatform plugin alone does not make a module
  desktop. A module with both an Android application and a desktop target is
  `ComposeMultiplatform` and exposes both platforms.

## Selection and session state

- A context bar sits between the header and the panels. It shows the selected
  module with its kind, the selected target (`Desktop`, `Debug`, `Release`, …),
  and the Setup summary.
- Before the first successful discovery the target is provisional: module
  `app`, `Android` platform, variant `Debug`.
- After discovery the previous selection is kept when the target still exists.
  Otherwise prefer `app` when it is launchable, then the only launchable module,
  then the first launchable module by path. For a module's target prefer the
  remembered platform and variant, then `Android Debug` when present, then
  `Desktop`, then the first discovered variant.
- The selected target is remembered per module for the session, including the
  chosen platform.
- Sync status is stored per target: idle, running, success with duration, or
  failure with a short reason. A target without a successful sync in this
  session is shown as `Sync needed`.
- Sync is not a hard gate for Build and Run: those actions may resolve
  dependencies themselves later.
- Refresh dependencies (`d`) runs the same pipeline for the selected target
  with Gradle `--refresh-dependencies`, so changing and dynamic dependency
  versions are re-resolved instead of served from Gradle's cache. It uses the
  same preconditions, phases, output and cancellation as Sync; success is shown
  as `Dependencies refreshed · <duration>`. Other targets keep their session
  state.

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

- Each phase shows pending, running, done or failed in the Sync panel.
- Failure attaches to the phase that failed: a short reason appears in the
  Sync panel and the full log stays in Output, including Gradle's
  `What went wrong`.
- Cancelling kills the process group so no Gradle child processes survive.
- After discovery the variant list updates from Gradle. If the selected target
  no longer exists, selection falls back using the rule above.
- If the project has no launchable module for the selected platform, Sync
  reports that there is no syncable target instead of starting dependency
  resolution.

## Screen

```
 app (Android) ▾  ·  Debug ▾                                   Setup ✓
┌─ Sync · app:Debug ─────────┐┌─ Build ────────────────────┐┌─ Run ──────────────────────┐
│ ✓ Configure project        ││ app · Debug                ││ ▸ Pixel 8 (emulator)       │
│ ✓ Discover modules (4)     ││ Not built yet              ││   Pixel 6a (unauthorized)  │
│ ✓ Discover variants (4)    ││                            ││   Medium Phone (AVD)       │
│ ✓ Resolve dependencies     ││                            ││                            │
│   Synced · 1.5s            ││                            ││                            │
└────────────────────────────┘└────────────────────────────┘└────────────────────────────┘
```

### Context bar

- Shows `<module> (<Kind>) ▾  ·  <target> ▾` on the left and
  `Setup ✓` / `Setup ✗ N` on the right.
- Included in the `tab` cycle: Context → Sync → Build → Run → Output.
- `←`/`→` switch between the module and target selector.
- `enter` opens an inline list below the bar: launchable modules with their
  kind, or the module's targets (`Desktop`, `Debug`, `Release`, …). `↑`/`↓`
  chooses, `enter` confirms, `esc` closes.

### Sync panel

- Title is `Sync · <module>:<target>`, for example `Sync · app:Debug` or
  `Sync · desktop:Desktop`.
- Shows the phases of the selected target, then the last result summary
  (`Synced · <duration>`) or a short failure reason with a pointer to Output.
- While running: spinner and the current phase.
- After switching to an unsynced target: `Sync needed`.
- Scrollable when content does not fit, as before.

### Build and Run panels

- Build no longer holds the variant list. It shows the selected target and its
  last build result per target, as described in [build.md](build.md).
- Run keeps the device list for Android and shows the desktop app session when
  a desktop target is selected.

### Setup view

- Full-screen view opened with `e`, replacing the body like fullscreen Output.
  `e` or `esc` closes it; `R` re-runs the cheap environment checks.
- **Environment** — `settings.gradle[.kts]`, `gradlew`, JDK, SDK, `adb`,
  `emulator`, with source and fix hint, using the resolution rules in
  `common.md`.
- **Modules** — module path, kind, targets (`Desktop`, variants) and sync
  status of the selected target. On narrow terminals
  the table switches to compact per-module rows with wrapped target lists.
- The environment checklist moves out of the Sync panel into this view. The
  context bar keeps only the compact summary.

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
- Side effects still go through `tea.Cmd` and messages; one task at a time.
- Build and Run stopped owning variant storage and read the shared target
  selection; Build is wired in [build.md](build.md), Run in
  [run.md](run.md).

## Acceptance

- In a multi-module Android project the context bar shows the module and its
  variants; Setup lists environment checks and all modules with kinds.
- Sync of the selected target resolves its dependencies, streams output,
  cancels cleanly, and reports the failing phase with the log in Output.
- `d` runs the selected target's sync with `--refresh-dependencies`, shows
  `Dependencies refreshed · <duration>`, and stays available from the footer.
- A second Android app module is not resolved while syncing the first one.
- Switching module or variant shows the correct per-target status and
  `Sync needed` for targets not synced in this session.
- A project with a desktop module lists it in Setup and can sync it without
  Android SDK, `adb`, a device or an AVD.
- No project files are created or modified by Sync.
