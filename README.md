# LightLaunchpad

A terminal launchpad for Android projects: sync, build, install and launch apps without opening Android Studio.

Early development.

## Stack

- Go
- Bubble Tea v2 — TUI
- Lip Gloss v2 — styling

## Requirements

- Go 1.27 or newer, to build from source
- JDK 17 or newer
- Gradle 8.0 or newer through the project's wrapper
- Android Gradle Plugin 8.0 or newer
- Android SDK for the project's compile SDK

## Build & run

```sh
make run       # run from source
make build     # build to bin/lightlaunchpad
make install   # install to ~/.local/bin/lightlaunchpad
```

## Usage

```sh
cd path/to/android-project
lightlaunchpad
```

The context bar under the header selects the launch module and, for Android
apps, its build variant. Press `e` for the Setup view with environment checks
and the discovered modules. Press `s` or `enter` in the Sync panel to run a full
sync for the selected target: configure the project, discover modules and
variants, and resolve dependencies. Press `b` or `enter` in the Build panel to
assemble the selected target. Press `r` or `enter` in the Run panel to install
and launch on the selected device, or to start and boot a stopped AVD and then
install and launch on it. Output streams into Output and `esc` cancels the
task.

Keys: any key skips the splash; `tab` / `shift+tab` switch between the context
bar and panels; `←`/`→` switch module and variant in the context bar, `enter`
opens the inline list; `↑`/`↓` select; `PgUp`/`PgDn`/`Home`/`End` scroll the
focused panel (or fullscreen output); `s` focuses Sync and starts it when ready;
`b` focuses Build and starts it when ready; `r` focuses Run and starts it when
ready; `R` refreshes the focused panel; `e` toggles the Setup view; `l`
toggles fullscreen output; `esc` closes a view or cancels a running task; `q`
or
`ctrl+c` quits.

Set `LLP_DEBUG=/tmp/llp.log` to write a debug log of startup and task events.

Product specs and the work plan live in [docs/specs](docs/specs).
