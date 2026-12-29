# Desktop Support Plan

Rework plan for launching desktop applications alongside Android apps. Shared
behavior lives in [common.md](common.md); deferred items live in
[backlog.md](backlog.md).

## Goal

LightLaunchpad can sync, build and run both Android and desktop applications,
whether they live in separate modules or in one Compose Multiplatform module
that has both an Android target and a JVM desktop target.

## Target model

A launch target becomes `(module, platform, variant)`:

- `platform` is `Android` or `Desktop`.
- `variant` exists only for Android targets and is empty for Desktop.
- A module has one or more targets. An Android application module has its
  variants; a JVM or Compose Desktop module has one Desktop target; a Compose
  Multiplatform module has both Desktop and its Android variants.
- Capabilities, sync status, build results, environment preconditions and the
  Run panel are evaluated per target, not per module.
- The context bar keeps two selectors: module, then target. The target list
  shows `Debug`, `Release` for an Android module, `Desktop` for a desktop
  module, and `Desktop`, `Debug`, `Release` for a mixed module.
- Selection defaults to `Android Debug` when a module has it. The chosen
  platform is remembered per module for the session, like the variant.

## Tasks

Status is either `Ready` (not started) or `Done`.

| Status | Task |
|--------|------|
| Ready | Introduce `Target = (module, platform, variant)` in the project model and key all per-target state by it |
| Ready | Replace the variant selector with a target selector and keep Android-only behavior unchanged |
| Ready | Discover desktop targets: JVM `application` modules and Compose Desktop targets in mixed modules |
| Ready | Make Sync work per target, including desktop dependency resolution and preconditions without SDK or `adb` |
| Ready | Build desktop targets by compiling the JVM artifact |
| Ready | Run desktop apps as a background app session that does not block the dashboard, with stop and exit status |
| Ready | Show target-specific state in Sync, Build, Run and Setup panels |
| Ready | Update the feature specs, roadmap and backlog |
| Ready | Verify on Android-only, separate desktop module and mixed Compose Multiplatform projects |

## Acceptance

- An Android-only project behaves as before.
- A project with separate Android and desktop modules launches either one.
- A Compose Multiplatform module offers Desktop and Android variants as
  targets and launches either platform.
- Switching targets shows the matching per-target status and never mixes state
  from another target.
- A running desktop app leaves the dashboard usable and can be stopped.
- Desktop targets do not require Android SDK, `adb`, a device or an AVD.
