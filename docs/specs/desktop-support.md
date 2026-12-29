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
  Run action and device drawer are evaluated per target, not per module.
- The target drawer (`t`) lists modules and their targets: `Debug`, `Release`
  for an Android module, `Desktop` for a desktop module, and `Desktop`, `Debug`,
  `Release` for a mixed module. The header shows the selected target chip.
- Selection defaults to `Android Debug` when a module has it. The chosen
  platform is remembered per module for the session, like the variant.

## Tasks

Status is either `Ready` (not started) or `Done`.

| Status | Task |
|--------|------|
| Done | Introduce `Target = (module, platform, variant)` in the project model and key all per-target state by it |
| Done | Replace the variant selector with a target selector and keep Android-only behavior unchanged |
| Done | Discover desktop targets: JVM `application` modules and Compose Desktop targets in mixed modules |
| Done | Make Sync work per target, including desktop dependency resolution and preconditions without SDK or `adb` |
| Done | Build desktop targets by compiling the JVM artifact |
| Done | Run desktop apps as a background app session that does not block the dashboard, with stop and exit status |
| Done | Show target-specific state in Sync, Build, Run and the target and Environment drawers |
| Done | Update the feature specs, roadmap and backlog |
| Done | Verify on Android-only, separate desktop module and mixed Compose Multiplatform projects |

## Acceptance

- An Android-only project behaves as before.
- A project with separate Android and desktop modules launches either one.
- A Compose Multiplatform module offers Desktop and Android variants as
  targets and launches either platform.
- Switching targets shows the matching per-target status and never mixes state
  from another target.
- A running desktop app leaves the dashboard usable and can be stopped.
- Desktop targets do not require Android SDK, `adb`, a device or an AVD.
