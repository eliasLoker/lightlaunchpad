# Common Specification

Shared rules for LightLaunchpad: interaction model, screen layout, execution and
environment handling. Feature specs build on this document.

## Scope (v1)

- Android and desktop projects: Android app modules, JVM/Compose Desktop
  modules and mixed Compose Multiplatform modules with both platforms.
- No config file. Selections and last results are remembered in-session only.
- All repository content is in English.

## Product principles

- **Always show state.** The dashboard is persistent, in the spirit of lazygit and
  lazydocker. No modal dialogs: lists, setup status and output are always visible.
- **No dead keys.** An unavailable action still explains why it cannot run and how
  to fix it.
- **Never mutate the user's project implicitly.** Do not create `local.properties`,
  rewrite Gradle files or walk through setup wizards.
- **Stream long-running work.** Gradle can take minutes (first wrapper download,
  dependency resolution), so output appears as it arrives and can be cancelled.

## Splash

- Shown once on launch: the Android mark above the wordmark, followed by a short
  accent rule and the version with the `Sync · Build · Run` strapline.
  On narrow terminals the brand falls back to the mark next to the app name;
  tighter layouts drop the rule and strapline, and the smallest keep only the name
  and version.
- The mark pulses, the wordmark lights up left to right, the rule grows from the
  center and the version line fades in. The final frame holds briefly; the whole
  splash lasts about 1.2 seconds.
- Any key skips it immediately, `ctrl+c` quits. Not shown again when returning to
  the dashboard.

## Screen layout

```
 ╲▄▄▄╱  LightLaunchpad
 ▐● ●▌  v0.0.1 (12)
 ▀▀▀▀▀  ~/projects/app
 app (Android) ▾  ·  Debug ▾                        Setup ✓
┌─ Sync · app:Debug ──────┐┌─ Build ──────────┐┌─ Run ──────────────────┐
│ ✓ Configure project     ││ app · Debug      ││ ▸ Pixel 8 (emulator)   │
│ ✓ Discover modules (4)  ││ Not built yet    ││   Pixel 6a (unauth.)   │
│ ✓ Discover variants (4) ││                  ││   Medium Phone (AVD)   │
│ ✓ Resolve dependencies  ││                  ││                        │
│   Synced · 1.5s         ││                  ││                        │
└─────────────────────────┘└──────────────────┘└────────────────────────┘
┌─ Output ─────────────────────────────────────────────────────────────┐
│ > :app:dependencies                                                  │
│ BUILD SUCCESSFUL in 4s                                               │
└──────────────────────────────────────────────────────────────────────┘
 s sync  d refresh deps  b build  r run  e setup  tab focus  ↑↓ select  l output  q quit
```

- **Header** — three lines matching the Android mark rows: app name, version, path
  to the project. When a newer release is known, the title row also shows an
  `↑ vX.Y.Z` update badge; details live in [update.md](update.md).
- **Context bar** — one line under the header: the selected launch module with
  its kind, its target (`Desktop`, `Debug`, `Release`, …) and a compact Setup
  summary (`Setup ✓` or `Setup ✗ N`). It is part of the focus cycle; selection
  rules live in [sync.md](sync.md).
- **Setup** — full-screen view toggled with `e`: the environment checklist
  (`settings.gradle[.kts]`, `gradlew`, JDK, SDK, `adb`, `emulator`, with sources
  and fixes) and the table of discovered modules with kinds and targets. It is
  the single place that shows whether the working directory is a supported
  project root and what is missing.
- **Sync** — phases of the selected target: Configure project, Discover modules,
  Discover variants, Resolve dependencies, plus the current status and last
  result. Feature details live in [sync.md](sync.md).
- **Build** — shows the selected target and its last build result, per target
  in session. It does not hold the variant list. Details live in
  [build.md](build.md).
- **Run** — run targets: connected devices with their states and stopped AVDs
  for Android, or the background app session for desktop, plus the current
  stage or last result. The selected row is the target for `r`. Details live in
  [run.md](run.md).
- **Output** — shared log of the current or last task. Always visible, starts with
  a `No output yet` placeholder so the layout never jumps, auto-scrolls to the
  tail and takes about half of the body height in the wide layout (a third when
  panels stack). It is part of the focus cycle: `↑`/`↓` scroll it by a line and
  `PgUp`/`PgDn`/`Home`/`End` page it, detaching from or returning to the tail.
  `l` expands it full-screen; scrolling during a task acts on Output regardless
  of focus. Long Output lines wrap inside the panel instead of being clipped.
  Gradle failures highlight the `What went wrong` section.
- **Footer** — one centered line of context-sensitive key hints at the very
  bottom. Keys are accented, labels muted, hints change with the active context
  (selection, running task, picker-free dashboard). During a running task
  `esc cancel` is shown. Colors come from `theme.go`. The dashboard footer
  shows `d refresh deps` after `s sync` and drops it only when the terminal is
  too narrow for even the core action hints. When an update is available it
  also shows `u copy update`; on narrow terminals it stays visible together
  with `l output` while less important hints are dropped first.
- On narrow terminals the action panels stack vertically, the context bar
  keeps the Setup summary visible while truncating the target text, and Setup
  switches its module table to compact rows. When content does not fit, panels
  scroll and show `▲`/`▼` markers on the border. At very low heights only the
  focused action panel and Output are shown. The context bar stays on top, and
  Setup replaces the body like fullscreen Output.

Panels are ordered left to right as the pipeline: Sync, Build, Run. Footer hints
follow the same order.

Each action panel shows its own status: idle hint, running spinner, short success
summary (e.g. `Synced · 1.5s`), or `✗` with a short failure reason.

Text from projects, devices and subprocesses is sanitized before rendering:
terminal control sequences and control characters are removed and tabs become
spaces. Every frame fills the terminal exactly, and content is clipped inside its
panel so it cannot shift or overwrite neighboring panels.

## Focus and keys

- `tab` / `shift+tab` cycle the context bar, action panels and Output; `↑`/`↓`
  select an item in the focused panel (or scroll Output when it is focused);
  `←`/`→` switch between the module and target selectors in the context bar;
  `enter` opens the inline module or target list there or runs the focused
  panel's action; `PgUp`/`PgDn` page through the focused panel and
  `Home`/`End` jump to its start or end.
- `r`, `b`, `s` work from anywhere and act using the selection in the matching
  panel: `s` starts Sync and `b` starts Build for the selected target when
  ready; `r` starts Run for the selected device or AVD, or explains why it
  cannot.
- `d` works from anywhere and refreshes the selected target's dependencies with
  Gradle `--refresh-dependencies`, using the Sync pipeline and the Sync panel.
- `e` toggles the Setup view.
- `R` refreshes the focused panel: Run refreshes devices and AVDs (shown as
  `R devices` in the footer only while Run is focused), Setup rechecks the
  environment.
- `l` toggles the Output panel full-screen.
- `u` copies the update command to the clipboard and prints it to Output when
  a newer release is available; otherwise it does nothing.
- `esc` closes a full-screen view or cancels a running task.
- `q` quits, but only while no task is running; during a task `q` is ignored.
- Default focus on launch is the Run panel.

While a task runs, all action keys are ignored; Output scrolling and toggling
fullscreen stay available, and `esc` / `ctrl+c` cancels the task.
If Run has exactly one online device, it is selected by default, so a single `r`
launches immediately.

## Execution model

- One task at a time. Actions are locked while a task runs.
- Subprocesses stream stdout/stderr line by line into Output through Bubble Tea
  messages. Gradle runs with `--console=plain`.
- Cancelling kills the whole process group so no child processes survive.
- Success is shown briefly in the action panel; failure shows a short reason in
  the panel and the full log in Output (expandable).
- Long-lived helper processes (Gradle runs, `adb track-devices`, desktop apps)
  follow the same pattern: start in a `tea.Cmd`, stream updates as messages,
  restart on failure. A desktop app keeps running after its launch task
  completes and is stopped explicitly.
- Sync, Build and Run results are remembered per target in-session only.

## Preconditions and tool resolution

Readiness is evaluated per action, not globally:

| Requirement                          | Sync | Build | Run |
|--------------------------------------|:----:|:-----:|:---:|
| Project root                         |  yes |  yes  | yes |
| `gradlew`, JDK                       |  yes |  yes  | yes |
| Android SDK (Android targets only)   |  yes |  yes  | yes |
| Android app module + variant         |  no  |  yes  | yes |
| Desktop target (desktop only)        |  no  |  yes  | yes |
| `adb` (Android targets only)         |  no  |  no   | yes |
| device or AVD (Android targets only) |  no  |  no   | yes |

- **Project root** is detected by `settings.gradle` or `settings.gradle.kts` in the
  working directory. Without it the app stays usable in a "not a project"
  state and explains what is missing.
- **Android SDK** is resolved from `local.properties` (`sdk.dir`), then
  `ANDROID_HOME`, then `ANDROID_SDK_ROOT`, then the platform default
  (`~/Library/Android/sdk` on macOS). The chosen source is shown in Setup.
- **`adb` and `emulator`** are taken from the resolved SDK first, then from `PATH`,
  so their version matches the SDK.
- **JDK** is resolved from `JAVA_HOME`, then `java` from `PATH`. Using Android
  Studio's bundled JBR is a later option.
- SDK resolution is passed to Gradle through the environment; project files are
  not modified.
- Startup checks are cheap filesystem and `PATH` lookups without running Gradle.
  Discovery and dependency resolution happen only inside Sync.
- Sync discovers modules and variants when they are not known yet, then resolves
  the selected target if there is one. Build requires discovered model state,
  so before the first Sync it explains `Sync first to discover the project`.

Pressing an unavailable action points to the missing requirement and its fix
(`Install platform-tools`, `Set ANDROID_HOME`, `Generate the Gradle wrapper`).

Run requires `adb` for Android targets; starting a stopped AVD also requires
`emulator`. Desktop targets do not require the Android SDK, `adb`, a device or
an AVD.

## Architecture notes

- Domain logic is free of UI imports and testable without a terminal: project
  detection in `internal/project`, environment detection in `internal/android`,
  and the project model, sync, build and run engines in domain packages.
- Environment detection (`Environment`) is separate from the project model
  (`ProjectModel`: modules, kinds, targets); see [sync.md](sync.md).
- Side effects go through `tea.Cmd` and messages.
- Colors and styles live in `internal/ui/theme.go`; no raw colors in views.
