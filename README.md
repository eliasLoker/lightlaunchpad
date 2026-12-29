# LightLaunchpad

A terminal launchpad for Android projects: sync, build, install and launch apps without opening Android Studio.

Early development.

## Stack

- Go
- Bubble Tea v2 — TUI
- Lip Gloss v2 — styling

## Requirements

- Go 1.27 or newer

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

The Sync panel checks the project root and toolchain. Press `s` or `enter` in the
Sync panel to run `./gradlew help --console=plain`; output streams into Output and
`esc` cancels the task. Build and Run actions are not wired yet.

Keys: any key skips the splash; `tab` / `shift+tab` switch panels; `↑`/`↓` select;
`PgUp`/`PgDn`/`Home`/`End` scroll the focused panel (or fullscreen output);
`s` focuses Sync and starts it when ready; `b`, `r` focus the Build and Run panels;
`l` toggles fullscreen output;
`esc` closes it or cancels a running task; `q` or `ctrl+c` quits.

Set `LLP_DEBUG=/tmp/llp.log` to write a debug log of startup and task events.

Product specs and the work plan live in [docs/specs](docs/specs).
