# Common Specification

Shared rules for LightLaunchpad: interaction model, screen layout, execution and
environment handling. Feature specs build on this document.

## Scope (v1)

- Android and desktop projects: Android app modules, JVM/Compose Desktop
  modules and mixed Compose Multiplatform modules with both platforms.
- No config file. Selections and last results are remembered in-session only.
- All repository content is in English.

## Product principles

- **Actions first.** The single-frame screen keeps only actions permanently
  visible; readiness, selection, environment details and Output appear when
  they are needed. There are no general-purpose modal dialogs; only heavy or
  far-reaching maintenance actions open an in-frame confirmation dialog
  ([maintenance.md](maintenance.md)).
- **No dead keys.** An unavailable action still explains why it cannot run and how
  to fix it.
- **Never mutate the user's project implicitly.** Do not create `local.properties`,
  rewrite Gradle files or walk through setup wizards. Project creation in an
  empty folder is the only exception: it runs only after an explicit submit and
  delegates to the Android CLI ([templates.md](templates.md)).
- **Stream long-running work.** Gradle can take minutes (first wrapper download,
  dependency resolution), so output appears as it arrives and can be cancelled.

## Splash

- Shown once on launch: the Android mark above the pixel wordmark, followed by a
  short accent rule and the version with the `Sync · Build · Run` strapline.
  The `A` letters of the wordmark are accented. On narrower or shorter terminals
  the brand falls back to the mark next to the app name, then to the title
  alone; the smallest layouts keep only the version line.
- The mark pulses, the wordmark lights up left to right, the rule grows from the
  center and the version line fades in. The final frame holds for about half a
  second; the whole splash lasts about 1.2 seconds.
- Any key skips it immediately, `ctrl+c` quits. It is not shown again after
  startup. In an empty folder without a project the creation page opens
  directly after the splash, with no dashboard frame in between
  ([templates.md](templates.md)).

## Screen layout

The dashboard is one framed screen with a header, action bar, readiness area,
Output region and footer:

```
╭──────────────────────────────────────────────────────────────────────────────╮
│                                                                              │
│                            ╲▄▄▄╱  LightLaunchpad                             │
│                            ▐● ●▌  v0.3.2                                     │
│                            ▀▀▀▀▀  ~/projects/app                             │
│                         ↑ v0.4.0  :app · Debug ▾ [T]                         │
│   ╭─────────────╮  ╭─────────────╮  ╭─────────────╮                          │
│   │ [S] SYNC    │  │ [B] BUILD   │  │ [R] RUN     │                          │
│   │ resolve deps│  │ assemble app│  │ launch app  │                          │
│   │ ✓ synced    │  │ ✓ built 12s │  │ ● Pixel 8   │                          │
│   ╰─────────────╯  ╰─────────────╯  ╰─────────────╯                          │
│   [T] TESTS ✓ passed   [A] ADB TOOLS ✓ found   [C] ANDROID CLI ✓ found       │
│   [D] REFRESH DEPS ○ not refreshed   [G] STOP DAEMON                         │
│   ● SYNC synced   ● BUILD 12s   ● RUN Pixel 8                                │
│                                                                              │
├─ Output ─────────────────────────────────────────────────────────────────────┤
│   $ ./gradlew :app:assembleDebug                                             │
│   BUILD SUCCESSFUL in 12s                                                    │
├──────────────────────────────────────────────────────────────────────────────┤
│   s sync   t target   R device   e env   g daemon   l log   q quit           │
╰──────────────────────────────────────────────────────────────────────────────╯
```

- **Header** — a centered brand block with the Android-head logo with orange
  eyes, the LightLaunchpad title with an orange `A`, running version and project
  path (home replaced with `~`). A centered meta row carries the selected target
  as an orange chip (`<module> · <target> ▾`) followed by a blue `[T]` keycap
  and, when a newer release is known,
  an orange `↑ vX.Y.Z` update badge; details live in [update.md](update.md).
  While the target drawer is open the chip switches to the open state
  (`<module> · <target> ▴`, reversed blue) so the expanded list is obvious.
  The multi-row header always reserves the meta row: when neither the target
  chip nor the update badge is present, the row stays empty so discovering a
  target does not shift the content below.
  - At terminal height 20 or more: a blank row, the three-row lockup and the
    meta row.
  - At height 13-19 with content width at least 24: the lockup and meta row
    without the blank row.
  - Below that: a centered single-line compact brand with the `▰ LLP` mark,
    path, version, update badge and target chip; parts drop in that priority
    as width shrinks. The compact header is hidden when fewer than four body
    rows would remain, and a multi-row header is hidden when fewer than two
    body rows would remain.
- **Actions** — only actions are permanently visible. The deck is split into
  three fixed groups that also express priority: Target (Sync, Build and the
  Run slot), Project (Tests, ADB tools and Android CLI) and Maintenance
  (Refresh dependencies and Stop daemon, `g`). Group order and layout rules
  live in [maintenance.md](maintenance.md).
  - Before a launchable target is discovered the Target group shows only Sync
    and the Maintenance group shows only Stop daemon. After discovery the
    Target group holds Sync, Build and Run as primary actions and Maintenance
    gains Refresh dependencies. After the first successful Sync, the Project
    group shows `Tests` (`T`) for every project, `ADB tools` (`a`) for projects
    with Android modules and `Android CLI` (`c`) for projects with Android
    modules, regardless of the selected target; desktop-only projects hide ADB
    tools and Android CLI, and all three stay hidden before Sync. For a running
    desktop app the Run slot becomes `Stop app` with `esc`; Sync and Build stay
    available.
  - Wide terminals show the three groups as three rows. With at least 80
    content columns and 30 rows all groups use five-line tiles: border,
    bracketed single-letter keycap (`[S]`) and uppercase label, a muted
    one-line description of what the action does, status line, border. The
    description is static per action and fits the narrowest tile without
    truncation: Sync shows `discover & resolve` before discovery and
    `resolve deps` after, Build `assemble app`, Run `launch app`, Stop app
    `close app`, Refresh `re-resolve deps`, Stop daemon `stop gradle daemons`,
    Tests `run project tests`. Target actions use the blue primary border;
    Project and Maintenance actions are muted. Running fills the tile orange,
    including the description; success colors border and status green, failure
    red and cancellation orange. Disabled tiles are dimmed and show `blocked`
    (`locked` while a task runs).
  - When the terminal is wide but not tall enough for three tile rows, or too
    narrow for tiles, Project and Maintenance collapse to filled one-line
    buttons (`[T] TESTS`, `[A] ADB TOOLS`, `[C] ANDROID CLI`,
    `[D] REFRESH DEPS`, `[G] STOP DAEMON`) while the Target row keeps tiles;
    smaller terminals use
    compact buttons for every group, including `[S] SYNC`, `[B] BUILD`,
    `[R] RUN`, `ESC STOP APP`. Compact buttons carry no description line.
    Each group stays a separate row; a group whose buttons do not fit on one
    line stacks them in a left-aligned column. Single-letter keycaps are
    bracketed so the key does not read as the first letter of the label;
    multi-letter keys such as `ESC` stay bare. Below 46 content columns the
    action indent is removed. When height is tight the Maintenance row drops
    first, then Project, then trailing actions; hidden actions keep their keys
    and blockers.
  - Tile and button statuses: Sync shows `● discover` before discovery,
    `! needs sync`, `running…`, `✓ synced`, `✗ failed` or `■ cancelled`; Build
    shows `○ not built`, `✓ built`, `✗ failed` or `■ cancelled`; Run shows the
    ready device name, `! choose device`, `! no ready device`, `✗ no device`,
    `● ready` for a desktop target, `running…`, `✓ launched` or `✓ exited`;
    Stop app shows `● running`; Refresh shows `○ not refreshed`, `running…`,
    `✓ refreshed`, `✗ failed` or `■ cancelled`; Stop daemon shows `○ idle`,
    `running…`, `✓ done`, `✗ failed` or `■ cancelled`; Tests shows `○ not run`,
    `running…`, `✓ passed`, `✗ failed` or `■ cancelled` for the last run
    across test tasks; ADB tools shows `○ not checked`, `✓ found` or
    `✗ not found` from the environment `adb` check.
  - Once a task starts, the action set is frozen until the task finishes; the
    active action shows running and the other actions are locked.
  - Refresh dependencies and Stop daemon open a confirmation dialog with their
    full risks before starting ([maintenance.md](maintenance.md)).
- **Readiness** — a compact telemetry strip under the action bar, for example
  `● SYNC synced 1.5s   ● BUILD 12s   ● RUN Pixel 8`. Markers are `●` for ready
  or successful, `!` for needed or warning, `✗` for blocked or failed and `■`
  for cancelled. Before discovery it states `● Initial sync needed · press s or
  click SYNC to analyze the project & find targets`, `Checking environment…`, the missing requirement and its fix, or
  that no launchable targets were discovered. While a task runs it shows the
  spinner, action tag, current stage and elapsed time (Sync and Refresh show
  their current phase, Run its stage, Build only the tag and elapsed time).
  - Pressing an unavailable action replaces readiness with
    `✗ <Action> blocked · <reason>` and `Fix: <hint>`; no action key is silently
    ignored. Detailed failure lines for Sync, Refresh, Build and Run appear under
    the summary.
  - When no launchable target is selected after discovery, readiness reports
    `! No launchable target selected · press t to choose or Sync again`.
- **Android CLI** — a framed page opened by `c` from the dashboard after the
  first Sync for projects with Android modules. It reports Android CLI status
  (not found, or found with path and version) in a bordered info card whose
  tone follows the status, lists the `Screenshots` tool and
  keeps it visible but disabled with the reason when the CLI is missing or
  unsupported. `Screenshots` is rendered as the same tile/compact button as the
  dashboard actions (with hover, pressed and click states via mouse), shows the
  install hint for the current OS with a docs link, and
  has `enter open`, `R recheck` and `esc back` footers. Entering checks the CLI
  when it has not been checked in this session; `R` always rechecks,
  `enter` opens `Screenshots` when the CLI is found and supported. The CLI
  check is optional and never changes Sync, Build or Run readiness.
- **ADB tools** — a framed page opened by `a` from the dashboard after the
  first successful Sync for projects with Android modules. Its bordered status
  card reports `adb` status: found with version and path, or missing with the
  per-OS install hint and a link to the official Android docs. The Tools list
  contains `Screenshots` (`device & emulator`), enabled only when `adb` is
  found and otherwise visible but disabled with `adb is not installed`. Device
  selection reuses Run's state and rules: a single ready device or the shared
  manual selection resolves automatically, while no ready device or several
  ready devices without a selection show Run's status and an explanation to
  choose a device from the dashboard device list. The page never opens the
  device drawer or starts an AVD. `R` refreshes `adb`, devices and AVDs;
  entering checks `adb` once per session. `enter` captures the resolved ready
  device with `adb -s <serial> exec-out screencap -p`; `o` opens that device's
  screenshots folder without running `adb`; `l` opens full-screen Output;
  `esc` returns to the dashboard. Capture is a cancellable, silent task whose
  PNG is written atomically to a per-device cache folder outside the project,
  streams stderr to Output, opens the folder on success and keeps earlier
  screenshots on failure or cancellation. Failures show a short reason on the
  page with full detail in Output, and folder opener failures keep the saved
  file. See [adb-tools.md](adb-tools.md).
- **Screenshots (preview list)** — opened by `enter` on `Screenshots` in
  Android CLI; opening it starts project-wide discovery with
  `android preview list` for every Android module and shows a framed
  `module -> file -> preview` list with a bordered status card above it,
  non-selectable headers, module errors
  under their headers, `✓ generated` markers (with image count when several
  configurations exist) from the preview cache and an
  empty state when no previews exist. The footer offers `↑↓ select`,
  `enter render and open` (or `enter regenerate` on a generated row),
  `o open`, `R rescan`, `l log` and `esc back`; discovery and rendering run as
  cancellable tasks with progress and streamed Output, and cancellation returns
  from discovery to Android CLI and keeps the list during rendering. Rendering
  writes the configuration PNGs to the cache folder outside the project and
  opens that folder in the system file manager; the list keeps its selection
  afterwards and reports opener failures.
  See [screenshots.md](screenshots.md).
- **Tests** — a framed page opened by `T` from the dashboard after the first
  Sync. Suites are Gradle host JVM test tasks discovered per module and
  rescanned with `R`; each distinct task name gets a tab with a suite count,
  and a single discovered task name hides the tab strip. Each tab keeps its
  own summary, list, selection and results. A bordered summary card reports
  the last run for the active tab with suite and test counts, duration and
  outcome tone. Suites are grouped by project model module order with
  non-selectable module headers; module discovery errors stay under their
  headers and do not hide other modules. The footer offers `↑↓ select`,
  `enter run suite`, `a run all`, `←→ task`, `R rescan`, `l log` and
  `esc back`. `enter` runs the focused suite and `a` runs every suite on the
  active tab in module order, continuing
  after failures. Runs show `Running N/M · :module:task` progress, stream
  Output below the list, use the shared task and Output rules and play the
  completion click or thump; cancellation is silent. Unavailable actions
  explain the reason and fix in the summary area. An empty project or task
  explains how to add tests and rescan. See [tests.md](tests.md).
- **Project creation** — when the working folder is empty (nothing except
  `.git` and `.DS_Store`) and has no settings file, a full-screen creation page
  opens instead of the dashboard. It checks the Android CLI, lists templates
  from `android create --list`, validates a folder-derived Name and Application
  ID form, runs creation as a cancellable task with streamed output, and hands
  off to the dashboard with `Project created`, the creation log in Output and
  the initial-sync state without auto-Sync. Missing CLI shows per-OS install
  instructions, and a failed probe shows its reason and output. Creation is
  the only flow that writes to the working folder, and only after an explicit
  submit. See [templates.md](templates.md).
- **Environment** — opened by `e` in place over the readiness area: the action
  bar stays and Output stays visible underneath. It is titled
  `Environment · Android` or `Environment · Desktop`, lists checks relevant to
  the selected platform (or the platform-neutral Gradle checks before
  discovery) with ✓/✗, details, sources and `Fix:` hints, and scrolls its own
  content with `▲`/`▼` markers. `R` rechecks the environment, and `e` or `esc`
  closes it.
- **Selection drawers** — the target drawer (`t`) and device drawer (`R`, or
  Run when selection is needed) replace the action bar and readiness area,
  keeping Output visible underneath with at least two or three rows when space
  allows. The drawer block always occupies the same height as the closed
  action-and-readiness block, so opening, closing or scrolling a drawer never
  shifts the Output divider or its contents. The divider carries key hints in
  brackets (`Targets [↑↓ wheel] [Enter] [Esc]`, `Devices [↑↓ wheel] [Enter]
  [R] [Esc]`) and shows how many rows are hidden above or below (`▲ N`/`▼ N`)
  whenever the list does not fit. Pressing `t`, `e`, `l` or `esc` still works
  from inside a drawer.
- **Output** — the shared log of the current or last task, full width. It is
  absent before the first task, compact when idle after success (the last rows,
  anchored above the footer), expanded while a task runs and after failure or
  cancellation, and full-screen on `l`. The header divider reads `Output`, or
  `Output · full-screen`. The divider also carries contextual reading hints in
  brackets: `[l] full-screen` when compact, `[l] full-screen [↑↓] scroll` when
  expanded, and `[Esc] close` in full-screen; hints drop before the `▲`/`▼`
  overflow markers when width is tight. Compact Output shows the available tail (up to two
  rows normally, fewer when the log is short or height is tight), with `↑`
  expanding it one row above the tail. Success collapses Output only while the
  user is still following the tail; a scrolled log stays expanded. Repeated `↑`/`↓`
  presses within a short pause accelerate the scroll step up to a small cap;
  changing direction or pressing another key resets it. Long lines
  wrap inside the output region, lines starting with `$ ` are accented, and
  Gradle failures highlight `FAILED` and the `What went wrong` section.
- **Footer** — the only place for keyboard hints: keys accented, labels muted,
  hints change with the open drawer, full-screen view or task state. Hints are
  prioritized and less important ones drop first on narrow terminals: update,
  log and cancel/close/esc first; quit next; target, device and env next; action
  hints next; the sound toggle last. The sound toggle is displayed after quit
  (or after the last hint when quit is absent) as a more accented pill, but has
  the lowest priority and disappears before any other hint when width is tight.
  While visible it is clickable, including during a task, but it is hidden in
  full-screen Output so mouse tracking stays off for native selection; when
  hidden, `M` still works. When at least one hint is hidden by the
  width, the hint group ends with a `◂▸ widen` indicator (`◂▸` only when even
  the full label does not fit); it is not a key and only reminds that a wider
  window reveals the missing hints. Maintenance hints such as `g daemon` sit
  after primary and Project hints in the maintenance priority tier. During a
  task it shows `esc cancel` plus Output hints; in a selection drawer it shows
  `esc close`; in Environment it shows scrolling and `R recheck`; in a
  confirmation dialog it shows only `[Enter] confirm` and `[Esc] cancel`. The
  footer uses one hint row plus a divider
  when inner height is at least 9, one hint row when inner height is at least
  4, and is hidden below that.
- **Completion sounds** — successful and failed Sync, Refresh dependencies,
  Build and Run tasks play a short office cue: a soft, brief recorded mouse
  click on success and a low synthesised laptop-lid thump with a brief latch
  click on failure. Run succeeds when an
  Android app has been installed and launched, or when a desktop app process has
  started; closing the desktop app later is silent. Cancellation, stopping the
  app, cancelling a confirmation dialog, Stop Gradle daemon, blocked actions,
  project creation, ADB tools and everything in Android CLI and previews are
  silent. Sounds are played asynchronously through the system audio player, and a
  missing or failing player is ignored. The `M sound on` / `M sound off` footer
  hint switches all completion sounds for the session; click it when visible or
  press `M`, including while a task is running. Sound is on by default and the
  preference is not persisted.
- Below 4 columns or 2 rows the frame falls back to a single status line with
  no border.

Text from projects, devices and subprocesses is sanitized before rendering:
terminal control sequences and control characters are removed and tabs become
spaces. Every frame fills the terminal exactly, and content is clipped inside
its region so it cannot shift or overwrite neighboring content. Very tight
heights keep actions and blockers visible even when the header, Output or
footer cannot fit.

## Focus and keys

| Key | Action |
|-----|--------|
| `s` | Sync the selected target |
| `b` | Build the selected target |
| `r` | Run the selected target |
| `d` | Ask to confirm, then refresh the selected target's dependencies |
| `g` | Ask to confirm, then stop the Gradle daemons of the wrapper version |
| `t` | Open or close the target drawer |
| `R` | On the main screen for Android, open the device drawer and refresh devices and AVDs; inside Environment, recheck the environment; in ADB tools, refresh `adb`, devices and AVDs; in Android CLI, recheck the CLI; on the preview list, rescan previews; on the Tests page, rescan test tasks; on the creation page, recheck the CLI, reload templates or retry a failed probe or creation |
| `e` | Open or close Environment details |
| `c` | Open the Android CLI screen when the project has Android modules after Sync |
| `T` | Open the Tests page after the first Sync |
| `enter` | Confirm an open confirmation dialog; in ADB tools, capture the resolved ready device when `adb` is found; in Android CLI, open `Screenshots` when enabled; on the preview list, render and open the selected preview (regenerate on a generated row); on the Tests page, run the focused suite; on the creation page, choose a template, start creation or retry a failed creation |
| `a` | On the dashboard, open the ADB tools screen after Sync when the project has Android modules; on the Tests page, run every suite of the active task |
| `tab` / `shift+tab` | On the Tests page, switch the active task; on the creation form, switch between Name and Application ID |
| `←` / `→` | On the Tests page, switch the active task to the previous or next tab |
| `o` | In ADB tools, open the screenshots folder for the resolved ready device without running `adb`; on the preview list, open the cached preview folder for the selected preview without rendering |
| `l` | Toggle full-screen Output or the creation log; from a drawer, open Output full-screen |
| `u` | Copy the update command when an update is available |
| `M` | Toggle completion sounds for the session; works while a task runs and in full-screen Output |
| `esc` | Cancel a confirmation dialog, cancel a running task (including creation), close full-screen Output, close a drawer or Environment, stop a running desktop app; on the creation page, return to the template list from the form, return to the form from a failure, or quit on root states |
| `q` | Quit while idle (and on creation root states); ignored while a task runs; types text on the creation form |
| `ctrl+c` | Cancel a confirmation dialog or a running task; quit while idle |

- There is no focus cycle and no permanent panel focus. `tab`, `shift+tab` and
  `enter` on actions are removed; `tab`/`shift+tab` switch fields on the
  creation form or the active task on the Tests page, and `enter` only
  confirms the highlighted row in a drawer, captures a screenshot in ADB tools
  when a device is resolved, runs the focused suite on the Tests page, chooses
  a template or starts creation on the creation page, and retries failed
  creation.
- `↑`/`↓` move a drawer selection, the Tests suite selection or the creation
  template selection (with `PgUp`/`PgDn`/`Home`/`End` paging and jumping).
  Without a drawer, arrow and paging keys scroll Output; in Environment they
  scroll the checklist; on the creation page they scroll the probe or failure
  output. Drawers, the Tests list and Environment scroll their own content
  first, and Output keeps its scroll position when a drawer opens or closes.
- While a task runs, action keys, drawers and Environment are locked. Output
  scrolling, full-screen Output and cancellation stay available.
- While a confirmation dialog is open, only `enter`, `esc`, `ctrl+c` and dialog
  mouse controls act; all other keys and background controls are inert
  ([maintenance.md](maintenance.md)).
- `esc` resolves in this order: cancel an open confirmation dialog, close
  full-screen Output, close the open drawer or Environment, leave the Android
  CLI, ADB tools, Screenshots or Tests screen back to its parent (the
  dashboard, or Tests when closing full-screen Output on Tests), stop a running
  desktop app. During a running task it cancels the task instead. On the
  creation page it cancels a running creation, returns from the form to the
  template list, returns from a failure to the form, or quits on root states.
- Unavailable actions set the readiness blocker instead of starting; `d` before
  discovery explains that Sync must discover the project first. When an action
  that requires confirmation is unavailable, its key shows the blocker and no
  dialog opens.
- With one ready Android device, Run launches immediately and readiness names
  that device. With several ready devices or no valid manual selection, Run
  opens the device drawer; selecting a ready device there makes it the manual
  selection and closes the drawer. Selecting a stopped AVD starts it immediately.
  `R` always opens the device drawer to refresh and change the selection. For a
  desktop target `R` and the device drawer are inert and no Android controls
  are shown.

## Mouse

- Mouse controls are active on the dashboard, Android CLI, ADB tools and the
  Tests page while idle, except in full-screen Output. During the splash, while
  a task runs and in full-screen Output the
  application releases mouse tracking so native terminal selection and copying
  work without modifiers. Closing full-screen Output or finishing the task
  restores mouse controls.
- Hovering a clickable control highlights it without changing layout, text,
  selection or the keyboard cursor. Hover uses the dedicated violet accent
  (`#B388FF`), never the semantic blue, orange, green or red; pressing deepens
  it (`#6D3FE0`). A hovered action tile restyles the whole card — border, keycap,
  label, subtitle and status — so the semantic status color gives way while the
  pointer is over it. Releasing over the same control activates it, and dragging
  away cancels.
- Action tiles and compact action buttons activate the same actions as their
  keys, including blocker feedback for unavailable actions and task locking.
  The Stop app tile cancels the running desktop app. Refresh dependencies and
  Stop daemon open their confirmation dialog instead of starting immediately.
- Confirmation dialog buttons follow the same hover, pressed and release rules,
  and a click outside the card cancels it. While the dialog is open background
  controls are not clickable or hoverable; mouse confirmation stays disarmed
  until the pointer moves so the opening double-click cannot confirm it.
- On the Android CLI and ADB tools pages, the `Screenshots` tool uses the same
  hover, pressed and click states as dashboard actions; clicking it runs
  `enter`, including the no-op state when disabled or unresolved.
- On the Tests page, task tabs switch the active task, suite rows select on
  click, and clickable footer actions (`enter`, `a`, `Tab`, `R`, `l`, `esc`)
  run their keys with the same hover and pressed states as other controls.
  Module headers and discovery errors are not clickable.
- The target chip toggles the target drawer like `t` and shows the open state
  (`▴`) while the drawer is expanded. Selectable target rows and
  device rows are chosen on click like `enter`; clicking an unauthorized or
  offline device row shows the same notice as the keyboard. Non-selectable rows
  and the action bar shown inside Environment are not clickable.
- The mouse wheel mirrors the `↑`/`↓` keys: it scrolls Output on the dashboard
  and moves the drawer cursor or scrolls Environment while one is open.
- Interactive regions come from the rendered layout and include only visible
  parts of controls. Resizing, scrolling, opening or closing a drawer, a task
  state change and keyboard input clear hover and armed press state.

## Execution model

- One task at a time. Actions are locked while a task runs, including focused
  and all-suite test runs; test discovery runs after Sync and can be rescanned
  without starting another Sync.
- Subprocesses stream stdout/stderr line by line into Output through Bubble Tea
  messages. Gradle runs with `--console=plain`.
- Cancelling kills the whole process group so no child processes survive.
- Success collapses Output to its compact tail unless the user scrolled away;
  failure and cancellation keep Output expanded with the full log. Short
  failure reasons appear in readiness and the action tile.
- Long-lived helper processes (Gradle runs, `adb track-devices`, desktop apps)
  follow the same pattern: start in a `tea.Cmd`, stream updates as messages,
  restart on failure. A desktop app keeps running after its launch task
  completes, does not block other tasks, and is stopped explicitly.
- Sync, Build, Run and Refresh results are remembered per target in-session
  only.
- Project creation follows the streaming and process-group cancellation rules
  on the creation page; it is silent and hands off to the dashboard without
  starting Sync ([templates.md](templates.md)).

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
  state and explains what is missing. In an empty folder (only `.git` and
  `.DS_Store` allowed) startup opens project creation instead
  ([templates.md](templates.md)).
- **Android SDK** is resolved from `local.properties` (`sdk.dir`), then
  `ANDROID_HOME`, then `ANDROID_SDK_ROOT`, then the platform default
  (`~/Library/Android/sdk` on macOS, `%LOCALAPPDATA%\Android\Sdk` on Windows,
  `~/Android/Sdk` on Linux). The chosen source is shown in Environment.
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
`emulator`. Device screenshots in ADB tools require `adb` and a resolved ready
device, never Android CLI, and never affect Sync, Build or Run readiness.
Desktop targets do not require the Android SDK, `adb`, a device or an AVD.

## Architecture notes

- Domain logic is free of UI imports and testable without a terminal: project
  detection in `internal/project`, environment detection in `internal/android`,
  and the project model, sync, build and run engines in domain packages.
- Environment detection (`Environment`) is separate from the project model
  (`ProjectModel`: modules, kinds, targets); see [sync.md](sync.md).
- Side effects go through `tea.Cmd` and messages.
- Colors and styles live in `internal/ui/theme.go`; no raw colors in views.
