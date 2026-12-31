# Empty-folder Project Creation Plan

Plan for creating a project from Android CLI templates when LightLaunchpad is
started in an empty folder. Implementation follows [specs/common.md](specs/common.md)
and the feature specs; [specs/templates.md](specs/templates.md) is written with
the verified behavior and [specs/roadmap.md](specs/roadmap.md) is updated to
cover the new entry point.

## Status

Last updated: 2026-12-31.

Status values: `Not started`, `In progress`, `Blocked`, `Done`.

| Task | Status | Notes |
|------|--------|-------|
| T1. Domain: Android CLI templates and create runner | Done | `ListTemplates`, `ParseTemplateList`, `CreateArgs`, `CreateSpec`, `StartCreate` in `internal/androidcli/create.go`; probe commands time out; tests cover parsing, fallback, arguments, streaming, failure and cancellation |
| T2. Empty-folder rule and startup routing | Done | `project.IsEmptyDir` with injectable reader; synchronous routing after splash, no dashboard flash; non-empty folders keep the blocker |
| T3. Creation screen states and CLI install screen | Done | Checking, CLI install screen, probe error, template list, form, creating with streamed output and full log `l`, failed/canceled screen with retry and back to form, success handoff |
| T4. Form defaults, input and validation | Done | Name and Application ID defaults from the folder, `bubbles/v2` textinput, namespace mirrors Application ID, live inline errors, trimmed Name on submit, invalid form blocks creation |
| T5. Post-create handoff | Done | Environment re-detection with stale-result guard, project model and target state reset, dashboard with `Project created` status and creation log in Output, initial-sync state, no auto-Sync |
| T6. Tests and real-terminal verification | Done | Unit tests added for defaults, validation, normalization, form input/errors, create streaming, success handoff, failure, retry, cancel and full-screen log; manual matrix verified in a real pty on macOS: empty folder with CLI, empty folder without CLI, `.git`-only folder, non-empty folder blocker, real creation followed by manual Sync |
| T7. Specs and docs | Done | `specs/templates.md` added; roadmap, common, backlog, AGENTS spec list and this plan updated |

**Next action:** none — the feature is complete.

## Decisions

- Project creation uses the installed Android CLI (`android create`) only; no
  own templates, no desktop or Compose Multiplatform templates, no fallback.
- The creation screen opens automatically only when the folder is empty. An
  empty folder contains nothing except `.git` and `.DS_Store`.
- A non-empty folder without `settings.gradle[.kts]` keeps the current
  dashboard blocker (`Not an Android project`).
- Template list comes from `android create --list`; if parsing fails, a single
  default empty Compose activity template is offered.
- Creating the project is the only flow that writes to the working folder, and
  only after an explicit user action.
- No auto-Sync after creation: the dashboard shows `Sync needed` and the user
  starts Sync with `[S]`.
- No `--force`; the folder is empty by construction.
- The empty-folder check runs synchronously at startup, so after the splash the
  creation page opens directly with no dashboard frame in between.
- A found CLI whose `create --list` probe fails gets one generalized error
  screen with the reason and full output; only a missing CLI gets the install
  screen. No heuristics distinguish an outdated CLI from a failed probe.

## T1. Domain: Android CLI templates and create runner

Lives in `internal/androidcli` next to the existing detection and preview
scanning, using `runner.Session` for streaming and process-group cancellation.

- Availability check: existing `Detect` reports whether `android` exists,
  its path and version.
- Create support probe: `android --no-metrics create --list` with a short
  timeout and no network. A failed probe is a distinct state, not "missing".
- Template list: parse name, description and tags; an unrecognized format
  falls back to the default template entry.
- `CreateOptions` and `CreateArgs`: build arguments and run the command in the
  project folder:
  `android --no-metrics create <template> --name <name> --application-id <id> --namespace <id> --output <folder>`,
  plus `--sdk <SDKDir>` when the detected SDK path is set.
- Errors carry context; all stdout/stderr is captured for Output; `esc`
  cancels the whole process group.
- Unit tests: argument building, list parsing (recognized and unrecognized
  output), failed and canceled runs against a fake `android`.

## T2. Empty-folder rule and startup routing

- `internal/project`: `IsEmptyDir` that reports true when the folder has no
  entries other than `.git` and `.DS_Store`; injectable directory reader for
  tests.
- At startup, when no settings file is present:
  - empty folder → creation page instead of the dashboard;
  - non-empty folder → current dashboard and blocker.
- The environment check still runs in parallel; routing happens before the
  splash ends, so no dashboard frame is shown for an empty folder.
- Once the creation page is active there is no dashboard to return to, so
  `[Esc]`/`[q]` on its root states quits the program.

## T3. Creation screen states and CLI install screen

One full-screen `pageTemplates` styled like `pageCLITools`, with all strings in
`internal/ui/text_templates.go` and existing theme styles.

States:

1. **Checking** — spinner and "Checking Android CLI…".
2. **CLI missing** — install information screen:
   - states that Android CLI is required to create a project and that
     LightLaunchpad has no templates of its own;
   - exact per-OS/architecture command from `androidcli.InstallHint`;
   - documentation link (`androidcli.DocsURL`);
   - `[R]` rechecks the CLI without restarting, `[Esc]`/`[q]` quits.
3. **Probe failed** — CLI exists but `create --list` failed: one generalized
   error with reason and full output (scrollable), `[R]` retry, `[Esc]`/`[q]`
   quit.
4. **Template list** — arrow selection, `[Enter]` continues to the form.
5. **Form** — prefilled `Name` and `Application ID`, template shown in the
   heading; see T4.
6. **Creating** — spinner with recent output lines; `[Esc]` cancels; full log
   opens with `l` as in other tasks.
7. **Creation failed** — reason and output, `[Enter]`/`[R]` retries, `[Esc]`
   returns to the form.
8. **Success** — proceeds to T5.

Text input uses `charm.land/bubbles/v2` (textinput) rather than a hand-rolled
field, so cursor movement and paste work correctly.

## T4. Form defaults, input and validation

Defaults derived from the folder name:

- **Name:** words capitalized on `-`, `_`, `.` and spaces:
  `my-app` → `My App`, `lightlaunchpad` → `Lightlaunchpad`.
- **Application ID:** `com.example.` plus the folder name lowercased and
  stripped to alphanumerics: `my-app` → `com.example.myapp`. If the segment is
  invalid (starts with a digit, non-Latin characters, and so on), the default
  is `com.example.app`.
- Both fields stay editable; `namespace` mirrors the application ID; `minSdk`
  is not exposed and uses the template default.

Validation on every change, with inline error messages under the field:

- **Name:** non-empty after trimming; no control characters or newlines;
  Unicode is allowed.
- **Application ID:** ASCII `a-z`, `0-9`, `_` and `.` (uppercase input is
  lowercased); at least two dot-separated segments; no empty segments; each
  segment starts with a letter or `_`, not a digit and not a Java keyword
  (small built-in list). Leading/trailing whitespace in Name is trimmed on
  submit; Application ID accepts only allowed characters.
- While the form is invalid, `[Enter]` does not start creation and highlights
  the errors.
- Validation is deliberately shallow: anything it misses surfaces as the CLI
  failure state with its log, which remains the authoritative check.

A full validation mismatch with CLI rules is resolved by showing the CLI error,
not by growing the local rule set.

## T5. Post-create handoff

- Re-run environment detection and reset the project model for the working
  folder.
- Open the dashboard with a "Project created" status and the creation log in
  Output.
- Readiness shows the normal initial-sync state; Sync starts only on `[S]`.
- Missing JDK, wrapper or SDK needs after creation are left to the regular
  readiness hints.

## T6. Tests and real-terminal verification

- Domain unit tests from T1; empty-folder table tests; defaults and validation
  table tests.
- UI model tests: empty folder opens creation; non-empty keeps the blocker;
  missing CLI shows install screen and `[R]` rechecks; list → form → create →
  dashboard without Sync; invalid form never invokes create; failure and cancel
  paths; `.git`-only folder opens creation.
- Manual terminal matrix: empty folder with Android CLI, empty folder without
  Android CLI, folder with only `.git`, non-empty folder without a project,
  real creation followed by manual Sync.

## T7. Specs and docs

- Add `docs/specs/templates.md`: entry condition, states, validation, CLI
  install screen, generated-artifact caveat and no auto-Sync.
- Update `docs/specs/roadmap.md` (new entry point and the explicit exception to
  "project files are never modified"), `docs/specs/common.md` where shared UI
  rules apply, `docs/specs/backlog.md` if a gap remains, and the spec list in
  `AGENTS.md`.
- Move this plan to Done or remove it once the behavior is verified and specs
  are updated.

## Out of scope

Own templates; desktop or Compose Multiplatform project creation; editing
`minSdk`, namespace, SDK path or other CLI options; `--force` or creation in
non-empty folders; auto-Sync; modifying existing projects.
