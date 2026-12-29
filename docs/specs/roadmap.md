# Roadmap

Product scope of LightLaunchpad v1. Shared behavior and UI rules live in
[common.md](common.md); feature details live in [sync.md](sync.md),
[build.md](build.md) and [run.md](run.md); deferred work lives in
[backlog.md](backlog.md).

## Current scope (v1)

LightLaunchpad is a terminal launchpad for Android and desktop projects: it
syncs, builds, installs and launches apps without opening Android Studio. The
v1 product is complete and consists of:

- **Dashboard shell** — persistent header, context bar, Sync/Build/Run panels,
  Output and contextual footer with key hints; focus and selection model,
  inline module and target selectors, scrolling, resizing and narrow-terminal
  layout; splash on launch; in-session memory of selections and last results.
- **Environment and project model** — startup detection of the project root,
  `gradlew`, JDK, SDK, `adb` and `emulator` with their sources and fix hints;
  readiness computed per action and target; discovered modules with kinds,
  capabilities and targets: Android application variants, JVM/Compose desktop
  targets and both in one Compose Multiplatform module; kept separate from
  environment detection.
- **Sync** — one Gradle invocation driven by a generated init script for the
  selected target: configure the project, discover modules, discover variants
  and resolve Android or desktop dependencies; phase progress, per-target sync
  state, `Sync needed` after target changes and failure attribution; Refresh
  dependencies (`d`) with Gradle `--refresh-dependencies`; Setup view (`e`)
  with the environment checklist and module table; project files are never
  modified.
- **Build** — assemble the selected Android application module and variant
  with `./gradlew :<module>:assemble<Variant> --console=plain`, or compile the
  JVM artifact of a desktop target; output in the Output panel, last outcome
  and duration per target in the Build panel; desktop targets do not require
  the Android SDK, `adb` or an emulator.
- **Run** — Android: device list streamed by `adb track-devices` with ready,
  `unauthorized` and `offline` states; AVD list, starting a stopped AVD and
  waiting for boot; deduplication of running emulators against connected
  devices; refresh on focus, manual `R` and action completion; target
  revalidation before launch; single online device selected by default; install
  through `:<module>:install<Variant>` and launch via the resolved activity.
  Desktop: launch the selected target as a background `java` app session that
  leaves the dashboard usable, shows exit status and can be stopped with `esc`.
- **Update check** — release builds check the latest GitHub release once at
  session start, show an `↑ vX.Y.Z` header badge and a `u copy update` footer
  hint, and copy the installer command to the clipboard; the command is also
  printed to Output. No automatic download or install, no cache and silent
  failure; dev builds skip the check. Details live in [update.md](update.md).
- **Execution model** — one task at a time with action keys locked while it
  runs; streamed output and cancellation of the whole process group; short
  failure reasons in panels with the full log and Gradle `What went wrong` in
  Output; no config file and no implicit project changes.
