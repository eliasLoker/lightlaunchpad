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

The dashboard is currently a layout prototype: panels show placeholders and
commands are not wired yet.

Keys: any key skips the splash; `tab` / `shift+tab` switch panels; `↑`/`↓` select;
`r`, `b`, `s` focus the Run, Build and Sync panels; `l` toggles fullscreen output;
`esc` closes it; `q` or `ctrl+c` quits.

Product specs and the work plan live in [docs/specs](docs/specs).
