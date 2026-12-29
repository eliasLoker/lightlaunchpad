# Backlog

Deferred work, known gaps and future rework that is out of the current v1
scope. Shared behavior and UI rules live in [common.md](common.md); product
scope lives in [roadmap.md](roadmap.md); feature details live in
[sync.md](sync.md), [build.md](build.md) and [run.md](run.md).

## Deferred features

- **Desktop launch support** — desktop modules are detected and shown, but
  Build and Run report them as unsupported. Planned rework is tracked in
  [desktop-support.md](desktop-support.md).
- **Syncing all launchable modules at once** — Sync resolves only the selected
  target, so a broken dependency in another module or variant is reported only
  after that target is synced. A full project sync would resolve every
  launchable module and variant.
- **Android Studio bundled JBR as a JDK fallback** — JDK is resolved from
  `JAVA_HOME`, then `java` from `PATH`; when neither is set, Studio's bundled
  runtime is not considered.
- **Mouse support** — the TUI is keyboard-only.
- **Looking for `settings.gradle[.kts]` in parent directories** — the project
  root is detected only in the working directory.
- **Richer project discovery** — only Android application variants are
  discovered; library module variants and composite or included builds are not
  modeled.

## Known limitations

These are deliberate trade-offs of v1, not planned work:

- No config file: selections and results are kept in session only.
- Startup checks do not run Gradle; discovery and dependency resolution happen
  only inside Sync.
- Project files are never modified; the sync init script lives in a temporary
  directory.
