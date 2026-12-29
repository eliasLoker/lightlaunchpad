# LightLaunchpad

A terminal launchpad for Android and desktop projects: sync, build, install and launch apps without opening Android Studio.

## Stack

- Go
- Bubble Tea v2 — TUI
- Lip Gloss v2 — styling

## Requirements

- Go 1.27 or newer, to build from source
- JDK 17 or newer
- Gradle 8.0 or newer through the project's wrapper
- Android targets: Android Gradle Plugin 8.0 or newer and the Android SDK for the project's compile SDK
- Desktop targets: a JVM `application` or Compose Desktop setup; desktop targets do not require the Android SDK, `adb`, a device or an AVD

## Build & run

```sh
make run       # run from source
make build     # build to bin/lightlaunchpad
make install   # install to ~/.local/bin/lightlaunchpad
```

## Usage

```sh
cd path/to/project
lightlaunchpad
```

Run from the project root containing `settings.gradle` or `settings.gradle.kts`.
The context bar under the header selects the launch module and its target:
`Desktop` for a desktop module, Android variants such as `Debug` and `Release`
for an Android app, and both for a Compose Multiplatform module.

Press `e` for the Setup view with environment checks and the discovered modules.
Press `s` to sync the selected target: configure the project, discover modules
and variants, and resolve dependencies. Press `d` to refresh the selected
target's dependencies with Gradle `--refresh-dependencies`. Press `b` to build
the selected target: assemble the Android application variant, or compile the
desktop target. Press `r` to run the selected target: install and launch on the
selected device, or start and boot a stopped AVD and launch on it. For a desktop
target, `r` starts the app as a background `java` session, leaving the dashboard
usable until the app exits or `esc` stops it. Output streams into the Output
panel, wraps long lines, highlights Gradle's `What went wrong` section, and
`esc` cancels the current task.

Keys: any key skips the splash; `tab` / `shift+tab` cycle the context bar,
action panels and Output; `←`/`→` switch between the module and target
selectors in the context bar, and `enter` opens the inline list; `↑`/`↓`
select an item in the focused panel or scroll Output when it is focused;
`PgUp`/`PgDn`/`Home`/`End` page or jump through the focused panel or Output;
`s` focuses Sync and starts it when ready; `d` focuses Sync and refreshes
dependencies; `b` focuses Build and starts it when ready; `r` focuses Run and
starts it when ready; `R` refreshes the focused Run devices and AVDs or rechecks
the Setup environment; `e` toggles the Setup view; `l` toggles fullscreen
Output; `esc` closes a view, stops a running desktop app or cancels a running
task; `q` quits when no task is running and is ignored during a task; `ctrl+c`
cancels a running task or quits.

Set `LLP_DEBUG=/tmp/llp.log` to write a debug log of startup and task events.

Product specs and roadmap live in [docs/specs](docs/specs).
