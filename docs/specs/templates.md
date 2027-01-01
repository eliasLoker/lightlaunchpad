# Project Creation

Creating a project from Android CLI templates when LightLaunchpad starts in an
empty folder. Shared behavior and UI rules live in [common.md](common.md);
product scope lives in [roadmap.md](roadmap.md); deferred work lives in
[backlog.md](backlog.md).

## Goal

- Starting in an empty folder offers project creation instead of the dashboard
  blocker. An empty folder contains nothing except `.git` and `.DS_Store`.
- A non-empty folder without `settings.gradle[.kts]` keeps the dashboard
  blocker (`Not an Android project`).
- Creation delegates to the installed Android CLI (`android create`) only:
  no own templates, no desktop or Compose Multiplatform templates and no
  fallback when the CLI is missing.
- Writing to the working folder happens only after an explicit user action in
  the form. Creation is the only flow that writes to the user's project.
- Creation never runs Sync automatically. After success the dashboard shows
  the normal initial-sync state and Sync starts only with `s` or `[S]`.

## Entry and routing

- The empty-folder check runs synchronously at startup when no settings file
  is present. After the splash the creation page opens directly, with no
  dashboard frame in between; environment detection still runs in parallel.
- Once the creation page is active there is no dashboard to return to. On its
  root states `esc` and `q` quit the program; `ctrl+c` quits while idle and
  cancels a running creation. On the form `q` is text input and `esc` returns
  to the template list.
- The working folder is passed to the CLI as `--output`; no `--force` is used
  because the folder is empty by construction.

## States

One full-screen page with the familiar header and footer, styled like the
Android CLI screen.

### Checking

A spinner with `Checking Android CLI…`. The page looks up `android` on `PATH`,
reads its version and probes template support with
`android --no-metrics create --list`. `esc`/`q` quit.

### CLI missing

Shown only when the `android` executable itself is not found:

- states that Android CLI is required to create a project and that
  LightLaunchpad has no templates of its own;
- shows the exact per-OS/architecture install command and the Android CLI docs
  link;
- `R` rechecks the CLI without restarting the app; `esc`/`q` quit.

### Probe failed

Shown when the CLI exists but `create --list` fails or times out. One
generalized error screen shows the reason and the full CLI output (scrollable
with arrows, paging and home/end). No heuristics distinguish an outdated CLI
from a failed probe. `R` retries, `esc`/`q` quit.

### Template list

- Templates come from `android create --list` with name, description and tags;
  the template marked `(default)` is preselected.
- If parsing the list fails, a single default template entry is offered.
- Up/down (plus paging/home/end) move the selection, `enter` opens the form,
  `R` reloads the list, `esc`/`q` quit.

### Form

The selected template is shown in the heading with its description and tags.

- **Name** defaults from the folder name: words split on `-`, `_`, `.` and
  spaces, each capitalized and joined with spaces (`my-app` becomes `My App`).
- **Application ID** defaults to `com.example.` plus the folder name lowercased
  and stripped to `a-z` and `0-9`; an empty or invalid segment falls back to
  `com.example.app`.
- Both fields use the `bubbles/v2` text input and stay editable. `tab`,
  `shift+tab` and up/down switch fields; `enter` starts creation; `esc`
  returns to the template list.
- Application ID input is folded to lowercase and characters outside
  `a-z`, `0-9`, `_` and `.` are ignored. Namespace mirrors the Application ID;
  `minSdk` is not exposed and uses the template default.
- Validation runs on every change with inline errors under the field:
  - Name: non-empty after trimming; no control characters or newlines; Unicode
    is allowed. Leading and trailing whitespace is trimmed on submit.
  - Application ID: at least two dot-separated segments, no empty segments,
    each segment starts with a letter or `_`, and no segment is a Java keyword
    (`true`, `false` and `null` are included).
- While the form is invalid, `enter` does not start creation, highlights the
  errors and focuses the first invalid field. Validation is deliberately
  shallow; anything it misses surfaces as the CLI failure state, which remains
  the authoritative check.

### Creating

Runs `android --no-metrics [--sdk=<SDK>] create <template> --name=<name>
--application-id=<id> --namespace=<id> --output=<folder>` in the working
folder. The page shows a spinner and the recent output lines; `l` opens the
full-screen log and arrows scroll Output. `esc` cancels the whole process
group.

### Creation failed or canceled

Shows the failure reason or the canceled title plus the output log. `enter`
and `R` retry, `esc` returns to the form to edit details, `l` opens the full
log and arrows scroll. Creation tasks are silent.

### Success

- Environment detection runs again with the stale-result guard; the project
  model, targets, selections, device lists, per-target states and CLI state
  are reset for the working folder.
- The dashboard opens with `✓ Project created` and the creation log in Output
  (compact; full-screen with `l`).
- Readiness shows the normal initial-sync state; Sync is not started
  automatically. Missing JDK, Gradle wrapper or SDK requirements are left to
  the regular readiness hints.

## Generated artifacts

- This is the only flow that writes inside the working folder, and only after
  an explicit submit in the form. The exception to "project files are never
  modified" applies here.
- The Android CLI writes template files directly into the folder, including
  generated project files and `local.properties` derived from the detected SDK
  path passed with `--sdk`.
- A failed or canceled creation can leave partial files behind. The app does
  not clean up or roll back. Because the CLI refuses a non-empty output
  directory, a retry can fail with a not-empty error until the folder is emptied.

## Technical design

- Domain logic in `internal/androidcli/create.go`: availability through the
  existing detection, `ProbeCreate` and `ListTemplates` for the bounded-timeout
  `create --list` probe, `ParseTemplateList` with default fallback, `CreateArgs`
  and `CreateSpec`, and `StartCreate` through the shared `runner` session for
  streaming and process-group cancellation.
- Empty-folder rule in `internal/project/empty.go` (`IsEmptyDir` with an
  injectable directory reader).
- UI in `internal/ui/templates.go`, `templates_view.go` and
  `text_templates.go`; startup routing is decided in `New`.
- No domain or UI code depends on a config file; everything is derived from
  the working folder and the current session.

## Acceptance

- An empty folder (or one containing only `.git`/`.DS_Store`) opens project
  creation directly after the splash; a non-empty folder without a settings
  file keeps the `Not an Android project` blocker.
- Missing Android CLI shows install instructions, docs link and `R` recheck;
  a failed `create --list` probe shows the reason and full output with `R`
  retry.
- The template list uses `android create --list` and falls back to one default
  template when parsing fails.
- The form prefills folder-derived Name and Application ID, filters Application
  ID input, mirrors namespace, validates inline and blocks creation while
  invalid.
- Creation streams output, supports full-screen log and cancellation, and
  shows a retryable failure/canceled screen.
- Successful creation hands off to the dashboard with `Project created`, the
  creation log in Output and the initial-sync state, without starting Sync.
- Creation is the only flow that writes to the working folder, only after an
  explicit action, and never uses `--force` or runs in a non-empty folder.
