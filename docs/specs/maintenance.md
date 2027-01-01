# Maintenance Specification

Feature spec for main-screen action groups, confirmation dialogs and the
maintenance actions: Refresh dependencies and Stop Gradle daemon. Shared UI and
interaction rules live in [common.md](common.md); Refresh execution lives in
[sync.md](sync.md).

## Scope

- The dashboard action deck is organized into three fixed framed groups that
  also express priority: target pipeline, project pages and maintenance.
- Wide terminals show each group as a labelled frame with full buttons.
- Narrow and short terminals collapse frames and reflow groups without
  changing group order or hiding actions that still have room.
- The three levels use one accent family with decreasing contrast from top to
  bottom; status colors stay independent of the group tier.
- Refresh dependencies and Stop Gradle daemon both open a confirmation dialog
  that names every risk before the action starts.
- Stop Gradle daemon runs `./gradlew --stop` for the project's wrapper version.

## Action groups

Groups are ordered by priority and never reorder dynamically. Missing actions
only collapse their own slot; groups stay in this order:

1. **Target** — actions on the selected target: Sync, Build and Run. For a
   running desktop app the Run slot becomes Stop app and keeps its position.
2. **Project** — project pages: Tests (`T`), ADB tools (`a`) and Android CLI
   (`c`), with their existing visibility rules: Tests appears after the first
   successful Sync, while ADB tools and Android CLI appear for projects with
   Android modules after the first successful Sync.
3. **Maintenance** — Refresh dependencies (`d`) and Stop Gradle daemon (`g`).
   Refresh is present only when a valid target is selected. Stop Gradle daemon
   is present whenever the dashboard is shown, including before discovery.

Group membership and order:

| Group       | Actions in order              |
|-------------|-------------------------------|
| Target      | Sync, Build, Run / Stop app   |
| Project     | Tests, ADB tools, Android CLI |
| Maintenance | Refresh dependencies, Stop daemon |

Before discovery the Target group contains only Sync and the Project group is
empty; the Maintenance group contains only Stop daemon. Empty groups are
omitted and never leave a blank row. A group row holds its actions left to
right in the order above.

The groups are labelled `TARGET`, `PROJECT` and `MAINTENANCE`. Target buttons
use the bright primary style, Project buttons use a muted blue-gray secondary
style, and Maintenance buttons use the dimmest slate style. Hover, focus and
pressed states restore contrast. Status colors for running, success, failure,
cancellation and blockers override the group tone so state remains readable.

## Responsive layout

Three rows are the default on wide or full-screen terminals. As space shrinks,
the layout degrades in steps while keeping group order and meaning.

- **Full** (content width at least 80, height at least 30): each group is a
  five-line frame with its label embedded in the top border. Inside are full
  buttons with a keycap and label, a one-line description and a status line.
  All groups use the same equal-width three-column grid. Target and Project
  fill all three columns; Maintenance holds at most two buttons aligned to the
  first two columns and leaving the third empty. Buttons do not repeat the
  group border; hover and focus highlight their keycap, label and status.
  Descriptions must fit without truncation at the minimum width: Refresh uses
  `re-resolve deps`, Stop daemon uses `stop gradle daemons`.
- **Mixed** (content width at least 72, height at least 22, but not enough for
  full layout): Target keeps its five-line frame and full buttons; Project and
  Maintenance collapse to single-line labelled rows with compact buttons.
- **Compact** (everything else): frames collapse to labelled rows and every
  group uses compact single-line buttons. Each group remains a separate row.
  When Maintenance does not fit on one line its buttons stack one per line in
  a left-aligned column instead of wrapping across arbitrary columns; Project
  drops actions from the end instead. The group labels and tier colors keep the
  three priority levels readable.
- **Very narrow**: below 46 content columns the action indent is removed and
  group labels move onto their own row above their buttons. A compact button
  wider than the terminal truncates its label with an ellipsis while keeping
  its keycap and status marker visible. This repeats the existing behavior
  below 4 columns or 2 rows, where the frame falls back to a single status
  line.

Height rules:

- When the body cannot hold all three group rows, the Maintenance row is hidden
  first, then the Project row; the Target row stays visible last, matching the
  rule that tight heights keep the main actions and blockers visible.
- Hidden actions keep their keyboard shortcuts and still report blockers when
  pressed.
- Within a visible group, actions are never reordered. If even that group's
  last action does not fit, it is dropped from the end of the row.
- Opening a drawer or Environment replaces the action deck without moving the
  Output divider. A confirmation dialog is a modal overlay and leaves the
  dimmed dashboard, including its Output divider, in place.

In the mixed and compact modes, compact buttons keep their existing compact
status suffixes (`…`, `✓`, `✗`, `■`) and tone. Full status text remains on
tiles.

## Confirmation dialogs

Heavy or far-reaching actions ask for confirmation before they start. This is
the only exception to the no-modal-dialogs principle in [common.md](common.md).

- The confirmation dialog opens from the action key or by clicking its tile or
  compact button, only while idle and only when the action is available. An
  unavailable action shows its normal readiness blocker instead of a dialog.
  Actions locked by a running task do nothing.
- The dialog is a bordered modal card floating over the current dashboard.
  The dashboard remains visible behind it and is dimmed; the footer switches
  to `[Enter] confirm   [Esc] cancel`. The card is centred within the content
  area and adapts its height to the available body without covering the
  outer frame.
- The card shows a title, the action's full risk message and two buttons:
  `[Esc] Cancel` and the action's confirm label with its key in square
  brackets (`[Enter]`). Risk text wraps instead of
  truncating. When height is too small for the full card, the message area
  scrolls with `▲`/`▼` markers and the buttons stay pinned and visible. On
  narrow widths the buttons stack vertically, Cancel first.
- Cancel is the safe default visually. `Enter` confirms; `Esc`, `ctrl+c`, the
  Cancel button and a click outside the card cancel. Clicking the confirm
  button confirms.
- While the dialog is open all other keys are inert. Background controls are
  not clickable or hoverable. The key that opened the dialog does not confirm
  it.
- Key repeat cannot confirm: repeated Enter key events are ignored until a new
  press after the dialog has opened. A dialog opened by mouse ignores mouse
  activation until the pointer moves, so a double-click on the action cannot
  confirm itself.
- Confirming closes the dialog immediately, rechecks availability and starts
  the action. If it became unavailable, the normal readiness blocker is shown
  instead. Cancelling closes the dialog without changing state.
- Both actions ask every time; there is no "do not ask again" option.

## Refresh dependencies confirmation

Pressing `d` or clicking Refresh dependencies opens the confirmation dialog
instead of starting the task. Its title names the selected target, for example
`Refresh dependencies for :app · Debug?`.

The risk message must state all of the following:

- Gradle re-resolves every dependency of the selected target with
  `--refresh-dependencies`.
- It can take several minutes and downloads artifacts from the network.
- Dynamic and changing versions may resolve to newer versions.
- Project files are not modified.
- Cancelling keeps dependencies already refreshed in the Gradle cache and
  leaves the session result as not refreshed.

Buttons: `[Esc] Cancel` and `[Enter] Refresh`. Confirming starts the existing
Refresh pipeline from [sync.md](sync.md) unchanged, including phases, output,
cancellation, per-target result and completion sound.

## Stop Gradle daemon

- Label `Stop daemon`, compact label `STOP DAEMON`, key `g`, secondary style in
  the Maintenance group. The tile description is `stop gradle daemons`.
- It runs `./gradlew --stop` through the project wrapper with the resolved JDK.
  It needs the project root, Gradle wrapper and JDK only; no valid target,
  Android SDK, `adb`, device or prior Sync is required. When a requirement is
  missing the tile is disabled and shows `blocked`; pressing `g` shows
  `✗ Stop Gradle daemon blocked · <reason>` with the same `Fix:` hints as the
  other Gradle actions (`Generate the Gradle wrapper`, `Set JAVA_HOME` or
  install a JDK).
- The action follows the shared task model: one task at a time, streamed
  Output, process-group cancellation and locked action keys while it runs. It
  is silent: it never plays a completion sound and never changes Sync, Build,
  Run or Refresh readiness or results.
- Output shows the command and Gradle's output, including whether daemons were
  stopped or none were running.
- Tile status: `○ idle` initially, `running…` while stopping, `✓ done` on exit
  code 0, `✗ failed` on failure and `■ cancelled` after cancellation. The last
  result is kept per session at project scope. A successful run with no daemons
  still reports `✓ done`; Output carries the detail.

### Stop Gradle daemon confirmation

Pressing `g` or clicking Stop daemon opens the confirmation dialog titled
`Stop Gradle daemons?`.

The risk message must state all of the following:

- It runs `./gradlew --stop` for the Gradle version configured by this
  project's wrapper.
- It stops every daemon of that Gradle version, including busy daemons shared
  with other projects on this machine.
- Builds running in other projects on the same Gradle version can fail.
- Daemons of other Gradle versions are not affected.
- The next Gradle run starts a cold daemon and is slower.
- Project files are not modified.

Buttons: `[Esc] Cancel` and `[Enter] Stop daemons`. Confirming starts the stop
task described above.

## Footer and keys

- `d` asks to confirm Refresh dependencies; `g` asks to confirm Stop Gradle
  daemon. Both are ignored while a task runs.
- Footer hints include `a ADB tools` and `c Android CLI` in the Project tier
  after `T tests`, and `g daemon` in the Maintenance priority tier, followed by
  the sound toggle. In the confirmation dialog the footer shows only
  `[Enter] confirm` and `[Esc] cancel`.
- `esc` resolves confirmation dialogs before other esc targets: it cancels the
  open dialog first, then follows the existing order from [common.md](common.md).
- `ctrl+c` cancels an open confirmation dialog instead of quitting; a second
  `ctrl+c` while idle still quits.

## Tests

- Layout: group contents, labels and order; full framed three-column layout
  at wide/tall sizes; mixed and compact fallback; collapsing frames; column
  stacking within a group; very narrow truncation with visible keycap and
  status; dropping Maintenance then Project rows on short heights; hidden keys
  still report blockers; Output divider stability under dialogs and drawers.
- Dialogs: open from key and click; unavailable or locked actions never open a
  dialog; Enter confirms, Esc/ctrl+c/button/outside click cancel; key repeat and
  double-click cannot confirm; background input and hover are blocked; confirm
  rechecks availability; risk text wraps and keeps all lines; buttons stay
  visible on short and narrow cards.
- Refresh: dialog text and target title; confirming starts the existing refresh
  pipeline; cancelling changes nothing; completion sound unchanged.
- Stop daemon: available without a target but blocked without wrapper or JDK;
  runs `./gradlew --stop`; streams output; cancellation; statuses and session
  result; no completion sound; does not affect target readiness.
