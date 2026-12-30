# Build Specification

Feature spec for the Build action. Shared UI and interaction rules live in
[common.md](common.md); product scope lives in [roadmap.md](roadmap.md);
deferred work lives in [backlog.md](backlog.md).

## Scope

- Build is the second stage of the pipeline and operates on the selected launch
  target.
- It runs `./gradlew :<module>:assemble<Variant> --console=plain` for the
  selected Android application target, or compiles the JVM artifact of the
  selected desktop target through a generated init script.
- Output streams into the Output region; the Build tile and readiness show the
  last build result with duration.
- Build does not own variant storage and does not replace Sync. A discovered
  Android application module and variant are required before Build can start.
- No project files are modified and no config file is added. Build results are
  kept per target in session only.

## Preconditions

- Project root, `gradlew` and JDK are required; Android targets also require
  the Android SDK. Desktop targets do not require the SDK, `adb` or an emulator.
  See the resolution rules in [common.md](common.md).
- Discovery happens only inside Sync. Before the first successful discovery the
  model is empty and Build does not start: readiness explains
  `Sync must discover the project first` and points to `s`.
- The selected target must be a discovered Android application target with a
  discovered variant, or a discovered desktop target. A successful Sync is not
  required: Gradle resolves dependencies during the build.
- Non-application modules are not buildable.
- When a precondition is missing, the Build tile is disabled and pressing `b`
  expands readiness with the reason and fix instead of starting a build.

## Action and result

- `b` starts Build for the selected target. While a task runs all other action
  keys are locked, `esc` cancels, and cancellation kills the process group.
- Output starts with the command line
  (`$ ./gradlew :<module>:assemble<Variant> --console=plain` or
  `$ ./gradlew :<module>:llpDesktopBuild --console=plain`) and streams live
  into Output; `What went wrong` is highlighted as in Sync.
- The Build tile shows `○ not built` for a discovered target without a build in
  this session, `running…` with the tile filled orange while running,
  `✓ built` on success, `✗ failed` on failure and `■ cancelled` after
  cancellation. Readiness carries the duration and failure detail:
  - `● BUILD <duration>` on success, or `● BUILD built` when no duration is
    available;
  - `✗ BUILD failed` with `Build: <short reason>` underneath, showing the first
    line of Gradle's `What went wrong` section when present, otherwise
    `Exit code <N>`;
  - `■ BUILD cancelled` after cancellation.
- Build results are stored per target. Switching module, platform or variant
  shows the matching session result, or `○ not built` if that target has not
  been built.
- Build failure keeps the screen usable; the full log stays in Output. The
  Output region expands on failure and collapses to its compact tail after a
  successful build while the user is following the tail.
- Successful and failed builds play the corresponding completion sound;
  cancellation is silent. See [common.md](common.md).
- A desktop app running in the background does not lock Build: Sync, Build and
  `Stop app` remain available in the action deck.

## Screen

```
╭─────────────╮  ╭─────────────╮  ╭─────────────╮  ╭─────────────────────╮
│ [S] SYNC    │  │ [B] BUILD   │  │ [R] RUN     │  │ [D] REFRESH         │
│ resolve deps│  │ assemble app│  │ launch app  │  │ re-resolve deps     │
│ ✓ synced    │  │ ✓ built 12s │  │ ● Pixel 8   │  │ ○ not refreshed     │
╰─────────────╯  ╰─────────────╯  ╰─────────────╯  ╰─────────────────────╯
● SYNC synced 1.5s   ● BUILD 12s   ● RUN Pixel 8
```

The Build tile carries the label, keycap, description (`assemble app`) and short
status; readiness repeats the build duration or failure reason for the selected
target. Narrow terminals use the compact `[B] BUILD` button.

## Architecture notes

- The build engine lives in `internal/build`, free of UI imports and
  unit-testable. It reuses the shared process runner and process-group
  cancellation.
- The generated desktop build task disables the configuration cache and
  parallel project execution so projects that enable either can still build.
- Side effects still go through `tea.Cmd` and messages; one task at a time.
- Build state is separate from Sync state and keyed by the same target key.
