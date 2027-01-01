# Backlog

Deferred work, known gaps and future rework that is out of the current v1
scope. Shared behavior and UI rules live in [common.md](common.md); product
scope lives in [roadmap.md](roadmap.md); feature details live in
[sync.md](sync.md), [build.md](build.md), [run.md](run.md),
[tests.md](tests.md), [templates.md](templates.md),
[screenshots.md](screenshots.md) and [adb-tools.md](adb-tools.md).

## Deferred features

- **Broader test support** — the first Tests version runs each module's host
  JVM Gradle test tasks as suites. Kotlin/JS, Wasm and Kotlin/Native platform
  test tasks are not included. Test framework labels (JUnit 4, JUnit 5,
  kotlin.test) detected from imports, collapsing Android debug/release variant
  tasks, instrumented and platform UI tests, Compose UI tests, screenshot
  tests, benchmarks, running an individual test method, filtering by test name,
  multi-select subsets and per-suite log history are deferred. Test results are
  session-only and are not persisted across restarts.
- **More ADB tools** — ADB tools v1 only captures device and emulator
  screenshots. Logcat, APK install, shell, reboot, screen recording, a
  screenshot history screen and device-side file capture are deferred.
- **Screenshot pruning** — device screenshots accumulate per device in the
  cache folder and are never pruned or deleted in v1; deleting old captures or
  offering a retention limit is deferred.
- **Syncing all launchable modules at once** — Sync resolves only the selected
  target, so a broken dependency in another module or variant is reported only
  after that target is synced. A full project sync would resolve every
  launchable module and variant.
- **Android Studio bundled JBR as a JDK fallback** — JDK is resolved from
  `JAVA_HOME`, then `java` from `PATH`; when neither is set, Studio's bundled
  runtime is not considered.
- **Looking for `settings.gradle[.kts]` in parent directories** — the project
  root is detected only in the working directory.
- **Richer project discovery** — only launchable application modules are
  modeled as targets (Android application variants, desktop apps and Compose
  Multiplatform modules); Android library module variants and composite or
  included builds are not modeled.
- **Preview discovery for Compose Multiplatform libraries** — Android CLI
  only scans modules with `com.android.application` or `com.android.library`;
  Kotlin Multiplatform library modules using `com.android.kotlin.multiplatform.library`
  fail `preview list` (`generateDebugComposePreviewRunfiles`). Discovery scans
  application modules with `--all` to surface their dependent previews and
  filters duplicates once a library module scans successfully, but previews
  from unsupported library modules stay grouped under the app module and the
  library reports its CLI error. Rendering those FQNs through the app target
  works.
- **Windows completion sounds** — playback through `powershell.exe` and
  `System.Media.SoundPlayer` did not produce sound when launched from the TUI
  during the Windows manual check. Whether the problem is in the generated WAV,
  the PowerShell invocation or the environment is not yet isolated, and sound
  playback errors are currently ignored silently instead of being written to
  the `LLP_DEBUG` log.
- **Cross-platform opener verification** — the folder-opening flow was verified
  manually on macOS and Windows. The Linux opener (`xdg-open`) is covered by
  unit tests for command selection and waits for a manual check on Linux
  (non-blocking task 5.4 in [screenshots.md](screenshots.md)).
- **Automated real-project verification** — Gradle init scripts, desktop
  target detection and desktop build/run flows are covered only by unit tests
  with fakes; there are no fixtures or integration tests against real
  Android-only, separate desktop and mixed Compose Multiplatform projects, so
  those flows are verified manually.

## Known limitations

These are deliberate trade-offs of v1, not planned work:

- No config file: selections and results are kept in session only.
- Mouse controls capture terminal drag on the dashboard, Android CLI, ADB
  tools, the Tests page and selection drawers; selecting text there needs the
  terminal's selection bypass (usually `Shift` or `Option`). Full-screen Output
  and running tasks release mouse tracking for native selection.
- Gradle file changes are not watched: adding a module or variant requires Sync
  (or Refresh dependencies) to rediscover the project; existing targets pick up
  dependency changes on the next Build, Run or Refresh dependencies. Adding or
  removing test tasks requires `R` on the Tests page, and adding a test module
  requires a new Sync before its suites can be discovered.
- Startup checks do not run Gradle; discovery and dependency resolution happen
  only inside Sync.
- Screenshot cache files live outside the project in one folder per source
  file and are rendered fresh on every `enter`; stale cache files that no
  longer match a discovered preview are ignored and not cleaned up, while
  stale configuration PNGs of a rendered preview are pruned after a successful
  render without touching other previews in the same file folder. A preview
  function with several configurations keeps one list row and opens the file
  folder containing all configuration PNGs: Android CLI can only filter
  rendering by FQN and its render output has no parameters to map images back
  to list configurations.
- Project files are never modified outside explicit project creation; the
  sync init script lives in a temporary directory. Project creation runs the
  Android CLI in an empty folder and writes its generated files directly there,
  including `local.properties`; failed or canceled creation can leave partial
  files behind and is not rolled back, and the CLI refuses to retry until the
  folder is emptied.
- Project creation is Android-only and uses Android CLI templates exclusively:
  no own templates and no desktop or Compose Multiplatform project creation.
