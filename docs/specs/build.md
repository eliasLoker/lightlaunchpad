# Build Specification

Feature spec for the Build action. Shared UI and interaction rules live in
[common.md](common.md); product scope lives in [roadmap.md](roadmap.md);
deferred work lives in [backlog.md](backlog.md).

## Scope

- Build is the second stage of the pipeline and operates on the selected launch
  target from the context bar.
- It runs `./gradlew :<module>:assemble<Variant> --console=plain` for the
  selected Android application target, or compiles the JVM artifact of the
  selected desktop target through a generated init script.
- Output streams into the Output panel; the Build panel shows the selected
  target and the last build result with duration.
- Build does not own variant storage and does not replace Sync. A discovered
  Android application module and variant are required before Build can start.
- No project files are modified and no config file is added. Build results are
  kept per target in session only.

## Preconditions

- Project root, `gradlew` and JDK are required; Android targets also require
  the Android SDK. Desktop targets do not require the SDK, `adb` or an emulator.
  See the resolution rules in [common.md](common.md).
- Discovery happens only inside Sync. Before the first successful discovery the
  model is empty and Build does not start: it explains `Sync first to discover
  the project`.
- The selected target must be a discovered Android application target with a
  discovered variant, or a discovered desktop target. A successful Sync is not
  required: Gradle resolves dependencies during the build.
- Non-application modules are not buildable.
- When a precondition is missing, pressing `b` or `enter` in the Build panel
  explains the reason instead of starting a build.

## Action and result

- `b` and `enter` in the Build panel start the same Build action. While a task
  runs all other action keys are locked, `esc` cancels, and cancellation kills
  the process group.
- Output starts with the command line
  (`$ ./gradlew :<module>:assemble<Variant> --console=plain` or
  `$ ./gradlew :<module>:llpDesktopBuild --console=plain`) and streams live
  into Output; `What went wrong` is highlighted as in Sync.
- The Build panel shows:
  - selected target as `<module> · <target>` (`Debug`, or `Desktop`);
  - `Not built yet` for a discovered target without a build in this session;
  - spinner with `Building…` while running;
  - `✓ Built · <duration>` on success;
  - `✗ <short reason>` on failure, with `See Output` for a failed build and the
    first line of Gradle's `What went wrong` section when present, otherwise
    `Exit code <N>`;
  - `■ Canceled` after cancellation.
- Build results are stored per target. Switching module, platform or variant shows the
  matching session result, or `Not built yet` if that target has not been built.
- Build failure keeps the dashboard usable; the full log stays in Output.

## Screen

```
┌─ Build ────────────────────┐
│ app · Debug                │
│ ✓ Built · 1.5s             │
└────────────────────────────┘
```

Title stays `Build`, the first line is the selected target, and the remaining
lines are the result for that target. Content scrolls with the panel when it
does not fit.

## Architecture notes

- The build engine lives in `internal/build`, free of UI imports and
  unit-testable. It reuses the shared process runner and process-group
  cancellation.
- Side effects still go through `tea.Cmd` and messages; one task at a time.
- Build state is separate from Sync state and keyed by the same target key.
