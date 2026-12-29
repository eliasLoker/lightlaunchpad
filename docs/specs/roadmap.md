# Roadmap

Product scope of LightLaunchpad v1 and work deferred beyond it. Shared behavior
and UI rules live in [common.md](common.md); feature details live in
[sync.md](sync.md), [build.md](build.md) and [run.md](run.md).

## Current scope (v1)

LightLaunchpad is a terminal launchpad for Android projects: it syncs, builds,
installs and launches apps without opening Android Studio. The v1 product is
complete and consists of:

- **Dashboard shell** — persistent header, context bar, Sync/Build/Run panels,
  Output and contextual footer with key hints; focus and selection model,
  inline module and variant selectors, scrolling, resizing and narrow-terminal
  layout; splash on launch; in-session memory of selections and last results.
- **Environment and project model** — startup detection of the Android project
  root, `gradlew`, JDK, SDK, `adb` and `emulator` with their sources and fix
  hints; readiness computed per action; discovered modules with kinds and
  capabilities and Android application variants, kept separate from
  environment detection; desktop modules detected and listed but reported as
  unsupported.
- **Sync** — one Gradle invocation driven by a generated init script for the
  selected target: configure the project, discover modules, discover variants
  and resolve dependencies; phase progress, per-target sync state, `Sync needed`
  after target changes and failure attribution; Setup view (`e`) with the
  environment checklist and module table; project files are never modified.
- **Build** — assemble the selected Android application module and variant
  with `./gradlew :<module>:assemble<Variant> --console=plain`; output in the
  Output panel, last outcome and duration per target in the Build panel.
- **Run** — device list streamed by `adb track-devices` with ready,
  `unauthorized` and `offline` states; AVD list, starting a stopped AVD and
  waiting for boot; deduplication of running emulators against connected
  devices; refresh on focus, manual `R` and action completion; target
  revalidation before launch; single online device selected by default; install
  through `:<module>:install<Variant>` and launch via the resolved activity.
- **Execution model** — one task at a time with action keys locked while it
  runs; streamed output and cancellation of the whole process group; short
  failure reasons in panels with the full log and Gradle `What went wrong` in
  Output; no config file and no implicit project changes.

## Deferred

- Desktop module launch support.
- Syncing all launchable modules at once (full Sync resolves only the selected
  target).
- Android Studio bundled JBR as a JDK fallback.
- Mouse support.
- Looking for `settings.gradle` in parent directories.
