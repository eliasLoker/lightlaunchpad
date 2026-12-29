# Common Specification

Shared rules for LightLaunchpad: interaction model, screen layout, execution and
environment handling. Feature specs build on this document.

## Scope (v1)

- Android projects only, debug builds, a single app module by default.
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

- Shown once on launch: the wordmark centered on screen with the version below it.
  On narrow terminals the wordmark falls back to the Android mark with the app name.
- Lasts about 1.2 seconds; any key skips it immediately, `ctrl+c` quits.
- Not shown again when returning to the dashboard.

## Screen layout

```
 ╲▄▄▄╱  LightLaunchpad
 ▐● ●▌  v0.1.0 (1)
 ▀▀▀▀▀  ~/projects/app
┌─ Sync ─────────────────┐┌─ Build ──────────┐┌─ Run ──────────────────┐
│ ✓ settings.gradle.kts  ││ ▸ Debug          ││ ▸ Pixel 8 (emulator)   │
│ ✓ gradlew              ││                  ││   Pixel 6a (unauth.)   │
│ ✓ JDK 17               ││                  ││   Medium Phone (AVD)   │
│ ✓ SDK                  ││                  ││                        │
│ ✗ adb not found        ││                  ││                        │
└────────────────────────┘└──────────────────┘└────────────────────────┘
┌─ Output ─────────────────────────────────────────────────────────────┐
│ > :app:assembleDebug                                                 │
│ BUILD SUCCESSFUL in 4s                                              │
└──────────────────────────────────────────────────────────────────────┘
 s sync  b build  r run  tab focus  ↑↓ select  R refresh  l output  q quit
```

- **Header** — three lines matching the Android mark rows: app name, version, path
  to the project.
- **Sync** — project root and environment checklist: `settings.gradle[.kts]`,
  `gradlew`, JDK, SDK, adb. It is the single place that shows whether the working
  directory is an Android project root and what is missing, including the source
  of each resolved tool.
- **Build** — build variants. Only Debug in v1, but the panel is ready for a list.
- **Run** — run targets: connected devices and stopped AVDs. The selected row is
  the target for `r`.
- **Output** — shared log of the current or last task. Always visible, starts with
  a `No output yet` placeholder so the layout never jumps, auto-scrolls to the
  tail. `l` expands it full-screen; `PgUp`/`PgDn`/`Home`/`End` scroll it and
  detach from or return to the tail. Gradle failures highlight the
  `What went wrong` section.
- **Footer** — one centered line of context-sensitive key hints at the very
  bottom. Keys are accented, labels muted, hints change with the active context
  (selection, running task, picker-free dashboard). During a running task
  `esc cancel` is shown. Colors come from `theme.go`.
- On narrow terminals the three action panels stack vertically. When content
  does not fit, panels scroll and show `▲`/`▼` markers on the border. At very low
  heights only the focused action panel and Output are shown.

Panels are ordered left to right as the pipeline: Sync, Build, Run. Footer hints
follow the same order.

Each action panel shows its own status: idle hint, running spinner, short success
summary (e.g. `Synced · 12s ago`), or `✗` with a short failure reason.

## Focus and keys

- `tab` / `shift+tab` cycle panels; `↑`/`↓` select an item in the focused panel;
  `PgUp`/`PgDn` page through the focused panel and `Home`/`End` jump to its
  start or end; `enter` runs the focused panel's action.
- `r`, `b`, `s` work from anywhere and act using the selection in the matching
  panel: `s` starts Sync when ready, `b` and `r` focus Build and Run until their
  actions are wired.
- `R` refreshes the focused panel.
- `l` toggles the Output panel full-screen.
- `esc` / `ctrl+c` cancel a running task.
- `q` quits, but only while no task is running; during a task `q` is ignored.
- Default focus on launch is the Run panel.

While a task runs, all action keys are ignored; scrolling and toggling Output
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
- Long-lived helper processes (Gradle runs, `adb track-devices`) follow the same
  pattern: start in a `tea.Cmd`, stream lines as messages, restart on failure.

## Preconditions and tool resolution

Readiness is evaluated per action, not globally:

| Requirement                  | Sync | Build | Run |
|------------------------------|:----:|:-----:|:---:|
| Android project root         |  yes |  yes  | yes |
| `gradlew`, JDK, Android SDK  |  yes |  yes  | yes |
| application module           |  no  |  yes  | yes |
| `adb`                        |  no  |  no   | yes |
| device or AVD                |  no  |  no   | yes |

- **Project root** is detected by `settings.gradle` or `settings.gradle.kts` in the
  working directory. Without it the app stays usable in a "not an Android project"
  state and explains what is missing.
- **Android SDK** is resolved from `local.properties` (`sdk.dir`), then
  `ANDROID_HOME`, then `ANDROID_SDK_ROOT`, then the platform default
  (`~/Library/Android/sdk` on macOS). The chosen source is shown in Sync.
- **`adb` and `emulator`** are taken from the resolved SDK first, then from `PATH`,
  so their version matches the SDK.
- **JDK** is resolved from `JAVA_HOME`, then `java` from `PATH`. Using Android
  Studio's bundled JBR is a later option.
- SDK resolution is passed to Gradle through the environment; project files are
  not modified.
- Startup checks are cheap filesystem and `PATH` lookups without running Gradle.
  The full check happens inside Sync.

Pressing an unavailable action points to the missing requirement and its fix
(`Install platform-tools`, `Set ANDROID_HOME`, `Generate the Gradle wrapper`).

## Architecture notes

- Domain logic is free of UI imports and testable without a terminal: project
  detection in `internal/project`, toolchain and command logic in a separate
  package (e.g. `internal/android`).
- Side effects go through `tea.Cmd` and messages.
- Colors and styles live in `internal/ui/theme.go`; no raw colors in views.
