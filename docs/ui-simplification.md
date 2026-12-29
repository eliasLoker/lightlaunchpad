# UI Simplification Plan

Transition plan from the three-panel dashboard to a single-frame, action-first
TUI. Current behavior is defined by [specs/common.md](specs/common.md) and the
feature specs. This document tracks the migration; the specs are updated when
the new behavior is verified.

## Status

Last updated: 2026-12-30.

Every task must carry a status here and under its subsection. Update this table
when starting or finishing a task, so anyone opening this file immediately sees
where to continue. Do not start a task until the previous one is `Done`.

Status values: `Not started`, `In progress`, `Blocked`, `Done`.

| Task | Status | Notes |
|------|--------|-------|
| S0. Spike: single-frame prototype | Done | Prototype reviewed in a real terminal; layout and visual decisions recorded below |
| S1. Drawers and Output presentation | Done | Model and key dispatch migrated |
| S2. Single-frame shell, responsive layout and footer | Done | Single-frame renderer, responsive header/actions/Output/drawers/footer and rendering tests |
| S3. First-run screen, readiness and Environment | Done | Platform-neutral first-run checks, per-action readiness blockers, explicit no-launchable state and Environment drawer tests |
| S4. Action bar states and Refresh dependencies | Done | Per-target action states, separate Refresh result, progress with elapsed time and tests |
| S5. Target drawer | Done | Module paths, kinds, targets and per-target sync status; keyboard switching and selection recovery covered by tests |
| S6. Run selection, device drawer and desktop stop | Done | Drawer refresh, sole-device and manual readiness rules, every device state and desktop Stop app covered by tests |
| S7. Output lifecycle and scrolling | Done | Output visibility across task outcomes, compact `↑` expansion, scroll preservation across drawers and full-screen, tiny-height rendering and tests |
| S8. Update flow and secondary controls | Done | Update copy reveals hidden and compact Output; header badge, footer priority, copy messages and dev-build behavior covered by tests |
| S9. Remove legacy UI and replace UI tests | Done | Legacy panel renderers, helpers, old layout/output code and obsolete styles removed; UI tests exercise the single-frame screen and remaining task handlers |
| S10. Update specs and screenshots | Done | Shared and feature specs rewritten for the single-frame screen; `main_screen.png` and `splash_screen.png` replaced, README updated |
| S11. Full verification | Done | Automated checks and the manual terminal matrix ran across Android-only, mixed Compose Multiplatform and multi-module projects; discovered fixes are noted under S11 |

**Next action:** remove the throwaway prototype in `spikes/ui-simplification/`
before merging the migration.

## Goal

Keep the same capabilities behind a smaller and more predictable screen:

- only actions are permanently visible;
- readiness, selection, environment details and Output appear when needed;
- the log is full-width, absent while empty, and grows with the importance of
  the current task;
- keyboard navigation replaces focus cycling between permanent panels;
- Sync, Build and Run remain the three primary actions, with Refresh
  dependencies kept as a visible secondary action.

Domain packages (`internal/project`, `internal/android`, `internal/sync`,
`internal/build`, `internal/run`, `internal/update`) stay UI-free and keep their
current responsibilities. The UI continues to consume the same task, event and
result flows.

## Target screen

```
╭──────────────────────────────────────────────────────────────────────────────╮
│                                                                              │
│                            ╲▄▄▄╱  LightLaunchpad                             │
│                            ▐● ●▌  v0.3.2                                     │
│                            ▀▀▀▀▀  ~/projects/app                             │
│                         ↑ v0.4.0    :app · Debug ▾                           │
│   ╭─────────────╮  ╭─────────────╮  ╭─────────────╮  ╭─────────────────────╮ │
│   │  S  SYNC    │  │  B  BUILD   │  │  R  RUN     │  │  D  REFRESH         │ │
│   │ ✓ synced    │  │ ✓ built 12s │  │ ● Pixel 8   │  │ dependencies        │ │
│   ╰─────────────╯  ╰─────────────╯  ╰─────────────╯  ╰─────────────────────╯ │
│   ●SYNC synced   ●BUILD 12s   ●RUN Pixel 8                                   │
│                                                                              │
│                                                                              │
│                                                                              │
│                                                                              │
│                                                                              │
│                                                                              │
├─ Output ─────────────────────────────────────────────────────────────────────┤
│   $ ./gradlew :app:assembleDebug                                             │
│   BUILD SUCCESSFUL in 12s                                                    │
├──────────────────────────────────────────────────────────────────────────────┤
│   s sync   t target   R device   e env   u copy update   l log   q quit      │
╰──────────────────────────────────────────────────────────────────────────────╯
```

- **Header** — a centered brand block with the Android-head logo,
  LightLaunchpad title, running version, project path, selected target badge
  and update badge. On short terminals it collapses to a centered single-line
  brand/path/version header.
- **Actions** — Sync, Build and Run are primary, rendered as large four-row
  tiles on wide and tall terminals. Refresh dependencies is a secondary tile in
  the same deck, not a hidden shortcut. Before a launchable target is discovered
  only Sync is shown.
- **Readiness** — a compact telemetry strip for action state and blockers, with
  the relevant fix when an action cannot run. The full environment checklist
  opens in place over this area.
- **Selection** — the target list and the Android device/AVD list open inline
  below the header. Output stays visible underneath.
- **Output** — the shared current or last task log. It is hidden while there is
  nothing to show, compact when idle and anchored above the footer as a console
  pane, expanded while running and after failure, and full-screen on demand.
- **Footer** — the single place for keyboard hints. Hints change with the open
  drawer or task state; update and log hints keep their priority on narrow
  terminals.

## Decisions closed in S0

Reviewed in a real terminal on 2026-12-30 against the throwaway prototype at
`spikes/ui-simplification/`.

### Visual system

- Blue is the neutral structural and primary-action color.
- Orange marks active/running state, selection, updates and warnings.
- Green is reserved for success; red is reserved for errors and blockers.
- The brand header is centered: Android-head logo with orange eyes, the
  LightLaunchpad title with an orange `A`, running version and project path.
  The target badge is a filled orange chip; the update badge is orange text.
- Wide action controls are four-row tiles: keycap, large label, status line and
  border. Running fills the tile orange; success and failure color the border
  and status. Compact terminals use filled one-line buttons instead.
- Readiness uses a telemetry-style line such as
  `●SYNC synced   ●BUILD 12s   ●RUN Pixel 8`; running shows the action tag,
  phase and elapsed time.
- Section labels are blue, overflow markers are orange and footer hints are
  muted so they do not compete with actions.
- Compact Output sits just above the footer like a console pane.

### Layout breakpoints

- Full brand header (blank row + three-row lockup + centered target/update
  row) at terminal height 20 or more.
- Medium brand header (three-row lockup + target/update row, no blank row) at
  height 13-19 when content width is at least 24.
- Compact centered single-line brand header below that; it is hidden on very
  short terminals when fewer than four body rows would remain, so actions and
  blockers stay visible.
- Four-row action tiles when height is at least 16 and content width is at
  least 72; otherwise filled compact buttons flow and wrap. Below 46 content
  columns the action indent is removed.
- Footer uses one hint row plus a divider when inner height is at least 9, one
  hint row when inner height is at least 4, and is hidden below that.
- Footer hint priority: update, log and cancel/close/esc first; quit next;
  target, device and env next; action hints last because the actions are
  already visible.
- Compact Output shows the last two lines (one when height is tight) and is
  anchored above the footer. Expanded and failed Output take the remaining body
  height; full-screen Output takes the whole body below the header. Success
  collapses Output only while the user is following the tail.
- Selection drawers replace the action bar and readiness area; Environment
  keeps the action bar and replaces readiness. Output remains visible
  underneath with at least two or three rows when space allows, and drawers and
  Environment scroll their own content.
- The prototype uses fake version `v0.3.2`; production shows the running version
  from `version.Label()`.

The prototype is a throwaway visual reference and must be removed before
merging the migration.

### Refresh dependencies

The button keeps the existing meaning of `d`: it runs the Sync pipeline for the
selected target with Gradle `--refresh-dependencies`. It does not resolve every
target in the project and does not change dependency versions or other project
files. Before a target is discovered the button is hidden and `d` explains that
Sync must discover the project first. The current implementation already uses
`--refresh-dependencies`; this work makes the action visible and keeps its
pipeline, result and cancellation behavior.

## Interaction rules

| Key | Action |
|-----|--------|
| `s` | Sync the selected target |
| `b` | Build the selected target |
| `r` | Run the selected target |
| `d` | Refresh the selected target's dependencies |
| `t` | Open or close the target drawer |
| `R` | On the main screen for Android, open the device drawer and refresh devices and AVDs; inside Environment, recheck the environment |
| `e` | Open or close Environment details |
| `l` | Toggle full-screen Output; from a drawer, open Output full-screen |
| `u` | Copy the update command when an update is available |
| `esc` | Cancel a running task, close a drawer or full-screen view, or stop a running desktop app |
| `q` | Quit while idle; ignored while a task runs |
| `ctrl+c` | Cancel a running task; quit while idle |

- `tab`, `shift+tab`, focus moves and `enter` on permanent actions are removed.
  `enter` only activates the highlighted row in a drawer.
- `↑`/`↓` move a drawer selection. Without a drawer, navigation and paging keys
  scroll Output. Drawers and Environment scroll their own content first.
- While a task runs, action keys, drawers and Environment are locked. Output
  scrolling, full-screen Output and cancellation stay available, as today.
- `esc` resolves in this order: cancel task, close full-screen Output, close
  drawer or Environment, stop desktop app.
- With one ready Android device, Run launches immediately and Device is shown in
  readiness. With several devices or no valid selection, Run opens the device
  drawer. Selecting a stopped AVD starts it, an unauthorized or offline device
  explains why it cannot launch, and `R` always opens the drawer to refresh and
  change the selection.
- For a desktop target the device drawer, `R device` and Android checks are not
  shown. While the desktop app runs, the Run slot becomes `Stop app` and shows
  `esc`; Run does not start a second session.
- Pressing an unavailable action expands readiness with the reason and fix. No
  action key is silently ignored.

## Preserved behavior

The migration is complete only when all of the following still work through the
new screen.

- **Startup and shell** — splash, any-key skip, exact frame fill, clipping,
  sanitized project/tool/process text, terminal resize, overflow scrolling with
  `▲`/`▼` markers, and quitting without leaving helper processes running.
- **Environment and project model** — project root, Gradle wrapper, JDK, SDK,
  `adb` and `emulator` resolution with sources and fixes; per-action and
  per-platform readiness; cheap startup checks; discovery only in Sync; all
  module kinds and targets remain inspectable; target selection defaults,
  fallback, per-module memory and per-target session state.
- **Sync** — generated init script, four phases with the current phase and
  failed phase reported, streaming output, short failure reason, full log with
  highlighted `What went wrong`, process-group cancellation, per-target
  `Sync needed`, no-launchable-target handling, and no project file changes.
- **Refresh dependencies** — same Sync phases, output and cancellation with
  `--refresh-dependencies`; success reads `Dependencies refreshed · <duration>`;
  other targets keep their state.
- **Build** — Android assemble and desktop JVM build, per-target `Not built
  yet`, success with duration, failure reason, cancellation, desktop targets
  without SDK, and Build usable without a successful Sync once the target is
  discovered.
- **Run** — Android device states, stopped AVDs, running-emulator
  deduplication, `adb track-devices` with restart on failure, refresh when the
  device list opens, manual refresh, refresh after actions, AVD start and boot
  wait, device revalidation, installation, `applicationId` metadata lookup,
  launcher resolution and launch, cancellation that leaves a booted emulator
  running. Desktop apps start as a background session, stay stoppable, report
  exit status and do not block other tasks.
- **Execution** — one task at a time, action lock while running, short result
  and duration per target, full error detail in Output, and cleanup on quit.
- **Output** — current or last task only, command line at the start, live
  streaming, wrapping, auto-follow, scroll detachment and return, `PgUp`/`PgDn`/
  `Home`/`End`, full-screen mode, and Gradle failure highlighting.
- **Update** — one silent release check, `↑ vX.Y.Z` badge, `u copy update`,
  asynchronous clipboard fallbacks, command echoed to Output, and no update
  prompt on dev builds.
- **Screens covered by existing tasks** — Android-only, separate desktop and
  mixed Compose Multiplatform projects, including targets without Android SDK,
  `adb`, a device or an AVD.

## Subtasks

### S0. Spike: single-frame prototype

**Status:** Done — prototype reviewed in a real terminal on 2026-12-30; chosen
visual system, breakpoints and layout behavior are recorded under
[Decisions closed in S0](#decisions-closed-in-s0).

Build a throwaway Bubble Tea prototype with fake data only. Do not connect it to
the real task engines and do not merge it as production code.

Exercise first-run, steady state, target and device drawers, running, failure,
Environment, full-screen Output, a running desktop app, an update badge and an
unavailable action. Run it in a real terminal at wide, 80x24, narrow and short
sizes. Confirm the action-bar wrapping with Refresh dependencies, drawer
scrolling, log growth and collapse, hint priority, and the `esc` order.

Record the chosen breakpoints and any design changes in this document before
starting S1. Done when the prototype has been checked in a real terminal and
the open layout decisions are closed.

### S1. Replace focus state with drawers and Output presentation

**Status:** Done — `focusArea`, panel focus mapping, the context picker and
Setup view state are removed. Key dispatch now uses explicit drawer, Output
mode, active action and blocker state with tests for every key transition and
`esc` precedence. The legacy renderer was adapted minimally to read the new
state; S2 replaces it.

Rework the UI model around an explicit drawer state (none, target, device,
environment), Output visibility (hidden, compact, expanded, full-screen) and the
active action state. Remove `focusArea`, the context picker state, panel focus
mapping and setup-view state from the interaction model.

Rewrite key dispatch for the rules above, including task locking, unavailable
actions, `esc` precedence, desktop stop, quit and cancellation. Keep the existing
task/event handlers and domain calls intact.

Done when model tests cover every key transition and precedence rule, and no
key path depends on a focused permanent panel.

### S2. Single-frame shell, responsive layout and footer

**Status:** Done — the three-panel renderer, legacy layout modes and panel
focus borders are replaced by the single-frame screen. Header breakpoints,
tile and compact action bars, readiness area, Output region, drawers,
Environment scrolling and priority footer hints are rendered from the new
styles in `theme.go`. Rendering tests cover wide, narrow, short and resized
screens with long content and verify exact frame bounds.

Replace the three-panel renderer, layout modes and focus borders with the
single-frame screen: header, action bar, readiness area, Output region and
footer. Move all new styles into `theme.go`.

Layouts must keep actions and blockers visible, give Output the remaining width
and height, wrap or stack the action bar and footer hints when narrow, scroll
overflowing drawers and Environment, and fill the terminal exactly at very low
heights. Once a task starts, the action set does not change until the task
finishes; non-active actions are disabled while it runs.

Done when rendering tests cover wide, narrow, short and resized screens with
long project paths, long labels, long log lines and update badges, and no text
escapes its region.

### S3. First-run screen, readiness and Environment

**Status:** Done — first-run Sync and Environment use platform-neutral checks
until a target is discovered, readiness derives blockers from per-action
availability, failed discovery keeps the full action set, and discovered
projects with no launchable targets show an explicit state. Tests cover
first-run, blocked Sync, desktop requirements, stale blockers and Environment
drawer behavior.

Show only Sync before a launchable target is discovered, with no empty Output
box. Show the readiness summary and blocker explanation under the action; an
unavailable Sync names the missing requirement and its fix. When that Sync
finishes, show the full action set if discovery produced a launchable target,
even if a later phase failed. Show an explicit no-launchable-target state when
discovery finds none.

Make readiness the compact source of blockers for Sync, Refresh dependencies,
Build and Run, including desktop-specific requirements. Replace the environment
part of the full-screen Setup view with an Environment drawer opened by `e`:
checks relevant to the selected platform, sources, fixes and environment
recheck on `R`. The module table moves to the target drawer in S5. Preserve the
current per-action checks rather than one global ready/not-ready flag.

Done when first-run and blocked states are covered by tests and Environment
shows the same environment facts as the old Setup view without hiding Output
or becoming a separate full-screen mode.

### S4. Action bar states and the Refresh dependencies button

**Status:** Done — action states come from per-target results, Refresh keeps its
own result apart from Sync and shows `Dependencies refreshed · <duration>`,
readiness reports the current Sync phase or Run stage with elapsed time, and
tests cover success, failure, cancellation, target isolation, the
pre-discovery explanation and resize cases. Build has no stage signal and
shows its tag with elapsed time.

Render available actions from the selected target and task state. Show the
active action's running, success, failure and cancellation state; show progress
in readiness with the current Sync phase or Run stage and the elapsed time
(Build has no stage signal). Keep per-target results, failure reasons and
`Sync needed` when a target is selected.

Add Refresh dependencies as a visible secondary button in the action bar after
a target is discovered. It uses key `d`, the existing Sync task with
`--refresh-dependencies`, the same phase and failure reporting, and the result
`Dependencies refreshed · <duration>`. It is locked during tasks, hidden on the
first-run screen and wrapped by the narrow layout without becoming a footer-only
hint. It stays target-scoped and never edits project files.

Done when the button is exercised through success, failure, cancellation and
resize cases; before discovery `d` explains why no target is available.

### S5. Target drawer

**Status:** Done — the target drawer lists module paths, names when they differ, kinds, targets and per-target Sync status; non-launchable modules stay visible but cannot be selected. Tests cover info display, readiness refresh on selection, desktop-only and remembered desktop targets, vanished-variant recovery and per-target state isolation.

Replace the context bar and its two-step picker with an inline target drawer
opened by `t`. List discoverable modules and their launchable targets with
enough module kind and target information to replace Setup's module table;
non-launchable modules remain visible but cannot be selected.

Preserve selection fallback after discovery, remembered target per module,
per-target Sync, Build and Run state, and automatic selection when there is
only one choice. Selecting a target closes the drawer and refreshes readiness.
Empty selection inputs and vanished targets keep the existing recovery rules.

Done when multi-module, multi-variant, desktop-only and mixed Compose targets can
all be selected and switched by keyboard, with results never mixed between
targets.

### S6. Run selection, device drawer and desktop stop

**Status:** Done — Run opens the device drawer whenever selection is needed, including when no devices are found, and readiness matches the device Run will launch. Tests cover every device state, refresh and selection persistence, stopped AVD start, and the desktop Stop app slot with Sync and Build remaining available and no Android controls rendered.

Move the Android device and AVD list from the permanent Run panel into a drawer
opened by Run when selection is needed and by `R` at any time. Opening the
drawer refreshes the snapshot, AVDs and missing AVD names; refresh after an
action completes remains. Preserve device order, all states, running-emulator
deduplication, one-device auto-selection and keeping a valid manual selection
across refreshes.

Show the selected device and Run readiness in the main screen. Opening the
drawer with a stopped AVD selected and confirming starts it; unauthorized and
offline rows stay visible, explain their state and do not start a run. Keep
stages, failures, cancellation and post-run refresh.

For desktop targets, remove device UI and `R device`. While the app runs, replace
Run with `Stop app` using `esc`, keep access to Sync and Build, and preserve
background exit and failure reporting.

Done when Android run flow tests cover every device state and drawer transition,
and desktop run, exit, failure and stop work without showing Android controls.

### S7. Output lifecycle and scrolling

**Status:** Done — Output stays hidden before the first task, expands while a task runs and after failure or cancellation, and collapses after success only while following the tail. `↑` expands compact Output as in the prototype, scrolling works from the main screen, drawers and full-screen preserve Output and its scroll position, and tiny-height rendering is covered by tests.

Implement hidden, compact, expanded and full-screen Output. Before the first
task there is no Output region. While a task runs and after it fails, Output
takes the available body height. After success it collapses to the last lines
unless the user has scrolled away from the tail. Full-screen Output keeps its
task behavior and scrolling.

Without a focused Output panel, scrolling works from the main screen whenever
no drawer owns the keys. Preserve follow/detach behavior, all paging keys,
wrapping, styling, failure highlighting and clipping. Opening a drawer must not
discard Output or its scroll position.

Done when tests cover task start, success collapse, failure expansion, a
scrolled log that must not collapse, full-screen transitions and tiny heights.

### S8. Update flow and remaining secondary controls

**Status:** Done — `u copy update` now expands hidden or compact Output and follows the tail so the command and copy result stay visible, including tmux and terminal fallbacks. Update tests cover the header badge, narrow footer priority, hidden and compact Output, copy success, both fallbacks and dev-build skipping.

Keep the release check, badge, `u copy update`, clipboard fallbacks and the
`Update to ...` command written to Output. If Output is hidden or compact when
`u` is pressed, reveal enough of it to show the command and copy result. Keep
the badge visible whenever the main header is visible and give the update hint
the same narrow-terminal priority as today. Preserve task-time locking and
no-op behavior without an update.

Keep splash behavior and quit cleanup unchanged. Confirm the footer exposes the
contextual actions and drops less important hints first at narrow widths.

Done when update tests cover the new header, hidden/collapsed Output, copy
success, tmux and fallback messages, and dev builds still skip the check.

### S9. Remove the legacy UI and replace UI tests

**Status:** Done — legacy panel renderers, Setup/context/panel helpers, old viewport and output styling code and obsolete theme styles are removed. UI tests now assert the single-frame screen, drawers, readiness, action states and Output behavior; obsolete panel-level assertions and focus-era test names are gone. The untouched build start-failure handler is wired and covered, and the task duration fallback handles the middle-dot separator.

Delete the old three-panel dashboard, Setup renderer, context picker, focus
cycle, old layout calculations, obsolete styles and their tests. Keep shared
task and result handling. Update all `internal/ui` tests to exercise the new
drawers, readiness, action bar, Output modes and rendering through public
behavior rather than removed focus internals. Domain package tests should not
need changes.

Done when no old screen path is reachable, `go test ./...` and `go vet ./...`
pass, `gofmt -l .` is empty, and no dead panel helper or style remains.

### S10. Update specs and screenshots

**Status:** Done — `specs/common.md`, `sync.md`, `build.md`, `run.md`,
`update.md`, `roadmap.md` and `desktop-support.md` describe the single-frame
screen, drawers, Output states, keys and footer; `backlog.md` needed no UI
changes. Screenshots were replaced with `main_screen.png` and
`splash_screen.png` (the splash artwork changed with the new visual system),
README links and usage were updated, and the update badge/Output behavior in
the plan now matches the implementation.

Rewrite the shared rules in `specs/common.md` for the new layout, keys, drawers,
Output states and footer. Update `specs/sync.md`, `build.md`, `run.md`,
`update.md`, `roadmap.md`, `backlog.md` and current references in
`desktop-support.md`. Replace the main dashboard and splash screenshots under
`docs/screenshots/` using the `_screen` suffix. Update this plan's statuses and
remove decisions that no longer match implementation.

Done when no current spec still describes three permanent action panels, the
context-bar focus cycle, the Setup view or `R` as a focus-dependent key.

### S11. Full verification

**Status:** Done — `go test ./...`, `go vet ./...` and `gofmt -l .` pass; the
terminal matrix was exercised with the real binary against CommandsBox
(Android and desktop modules), TestTwoAppsInOneProject, TestTwoTargentInOneModule
and a non-project directory, including missing JDK/SDK checks, desktop without
SDK, single/multiple devices, stopped AVD startup, offline device, failure,
cancellation, update copy and fallbacks, scrolling, full-screen Output and
resizes to short and narrow terminals. Fixes found during verification:
generated Gradle tasks disable the configuration cache and parallel project
execution for projects that enable them; syncing another target keeps other
targets' sync state; the target drawer caps at six rows with scrolling; device
ordering puts ready devices first and only marks a chosen device as selected;
desktop Run uses the project's compile toolchain JDK. A standalone desktop-only
fixture was not created; desktop without SDK was verified on the mixed project.
Unauthorized/offline row behavior is covered by UI tests, with the offline row
also exercised manually against a dummy TCP device.

Run the automated checks, then verify the flows manually in a real terminal.
Use Android-only, separate desktop and mixed Compose Multiplatform projects,
plus a directory that is not a project. Cover missing environment pieces,
multiple modules and variants, Refresh dependencies, failure and cancellation,
single and multiple devices, unauthorized and offline devices, stopped AVD
startup and boot wait, desktop stop and exit, an available update, log scrolling
and resize from wide to narrow and short. Check that process groups and helper
processes are cleaned up after cancel and quit.

Done when the matrix above passes with no regression of the preserved behavior.

## Final acceptance

- The first screen contains one Sync action, its readiness explanation and no
  empty Output region.
- After discovery the screen has Sync, Build, Run and a visible Refresh
  dependencies button; every unavailable action explains itself.
- No action requires `tab`, a focused panel or a full-screen Setup view.
- Target and device selection appear only when needed and keep Output visible.
- Output is full-width, absent while empty, expanded when it matters and never
  collapses while the user is reading it.
- Refresh dependencies still runs the selected target's Sync pipeline with
  `--refresh-dependencies`.
- Android, desktop, update, cancellation, scrolling, resizing and all
  per-target session behavior match the preserved behavior list.
