


# LightLaunchpad

A terminal launchpad for Android and desktop projects: sync, build, install and launch apps without opening Android Studio.

<p align="center">
  <img src="docs/screenshots/splash_screen.png" alt="Splash screen" width="49%" />
  <img src="docs/screenshots/main_screen.png" alt="Main screen" width="49%" />
</p>

https://github.com/user-attachments/assets/8e2dd2b3-5d66-4baf-ad8d-3ba5dfb8dacf

## Latest release

[![Latest release](https://img.shields.io/github/v/release/eliasLoker/lightlaunchpad?style=flat-square&label=release&color=7ed09a&labelColor=0a0a0a&logo=github&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/eliasLoker/lightlaunchpad/total?style=flat-square&label=downloads&color=7ed09a&labelColor=0a0a0a&logo=github&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

[![macOS arm64](https://img.shields.io/badge/macOS-arm64-0a0a0a?style=flat-square&logo=apple&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Linux x86_64](https://img.shields.io/badge/Linux-x86__64-0a0a0a?style=flat-square&logo=linux&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Linux arm64](https://img.shields.io/badge/Linux-arm64-0a0a0a?style=flat-square&logo=linux&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Windows x64](https://img.shields.io/badge/Windows-x64-0a0a0a?style=flat-square&logo=windows&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Windows ARM64](https://img.shields.io/badge/Windows-ARM64-0a0a0a?style=flat-square&logo=windows&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

[Download the latest release](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

## Stack

- Go
- Bubble Tea v2 — TUI
- Lip Gloss v2 — styling

## Requirements

- macOS arm64, Linux x86_64/arm64, or Windows x64/ARM64 to run the prebuilt binaries
- Windows: Windows Terminal is required for the TUI
- Go 1.27 or newer, to build from source
- JDK 17 or newer
- Gradle 8.0 or newer through the project's wrapper
- Android targets: Android Gradle Plugin 8.0 or newer and the Android SDK for the project's compile SDK
- Compose preview screenshots (optional): Android CLI (`android`) with preview support; without it the `CLI tools` screen explains how to install or upgrade it
- Desktop targets: a JVM `application` or Compose Desktop setup; desktop targets do not require the Android SDK, `adb`, a device or an AVD
- Completion sounds (optional): `afplay` on macOS, or `paplay`, `pw-play` or `aplay` on Linux; if no player is available, sounds are skipped silently

## Install

### macOS and Linux

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

The installer detects the platform (macOS arm64 or Linux x86_64/arm64),
downloads the latest GitHub release, verifies its SHA-256 checksum and installs
`lightlaunchpad` to `~/.local/bin`. Set `INSTALL_DIR` to install elsewhere. If
`~/.local/bin` is not in `PATH`, the installer prints the line to add.

### Windows

Run this in PowerShell inside Windows Terminal:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
```

The installer detects Windows x64 or ARM64, downloads the matching release zip,
verifies the SHA-256 checksums, installs `lightlaunchpad.exe` to
`%LOCALAPPDATA%\Programs\lightlaunchpad` and adds that directory to the user
`PATH`. It needs no administrator rights. Open a new terminal after installing.

Each Windows release zip contains `lightlaunchpad.exe`, `install.ps1` and
`checksums.txt`, so it can also be installed without internet. Extract
`install.ps1` next to the zip and run:

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1 -Archive .\lightlaunchpad_<version>_windows_<arch>.zip
```

Add `-Checksums .\checksums.txt` with the release's outer checksums file to
verify the zip itself before extraction.

## Update

Release builds check the latest GitHub release once when a session starts. If a
newer version exists, the header shows a badge such as `↑ v0.0.2` and the footer
shows `u copy update`.

Press `u` to copy the update command to the clipboard; the command is also
printed to the Output panel so it can be copied manually. Then run it in a
terminal. The command depends on the OS.

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

Windows PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
```

The Unix installer replaces the binary in `~/.local/bin`; the Windows installer
replaces the binary in `%LOCALAPPDATA%\Programs\lightlaunchpad` and updates the
user `PATH`. Restart LightLaunchpad to use the new version. Updates are not
downloaded or applied automatically, and the check is skipped in local
development builds. Network failures are ignored silently. See
[docs/specs/update.md](docs/specs/update.md) for the exact behavior.

The macOS arm64 build and the Windows x64 build in Windows Terminal have been
verified manually. Linux x86_64/arm64 and Windows ARM64 builds are produced from
macOS but have not been verified on real hardware yet.

## Usage

```sh
cd path/to/project
lightlaunchpad
```

Run from the project root containing `settings.gradle` or `settings.gradle.kts`.
Before the first Sync the screen offers Sync and its readiness explanation.
After discovery the header shows the selected launch target and the action bar
offers Sync, Build, Run and Refresh dependencies. Press `t` to open the target
drawer: module paths, kinds, targets (`Desktop` for a desktop module, Android
variants such as `Debug` and `Release`, and both for a Compose Multiplatform
module) with per-target sync status.

After the first Sync, projects with Android modules also show a secondary
`CLI tools` tile (`c`). It reports whether Android CLI is available and opens
`Screenshots` (`enter`): a project-wide list of Compose `@Preview` functions
discovered with `android preview list`. `enter` on a preview renders just that
preview with `android preview render` to a cache folder outside the project
and opens that folder in the system file manager with all configuration PNGs;
`o` reopens a cached preview folder, `R` rescans and `esc` goes back. Android CLI is optional and never blocks Sync, Build or Run.
See [docs/specs/screenshots.md](docs/specs/screenshots.md) for details.

Press `s` to sync the selected target: configure the project, discover modules
and variants, and resolve dependencies. Press `d` to refresh the selected
target's dependencies with Gradle `--refresh-dependencies`. Press `b` to build
the selected target: assemble the Android application variant, or compile the
desktop target. Press `r` to run the selected target: install and launch on the
selected device, or start and boot a stopped AVD and launch on it. For a desktop
target, `r` starts the app as a background `java` session, leaving the dashboard
usable until the app exits or `esc` stops it; while it runs the Run slot becomes
Stop app. Output streams into the Output pane, wraps long lines, highlights
Gradle's `What went wrong` section and expands while a task runs or fails;
`esc` cancels the current task. Sync, Refresh dependencies, Build and Run play
a short office cue when they succeed or fail: a soft, brief mouse click on
success and a laptop-lid thump on failure; cancellation, CLI tools and previews
are silent. Toggle sound for the session with `M` or by clicking the
accented `M sound on` hint after `quit` in the footer. Like other hints it hides
first on narrow terminals; `M` keeps working.

Keys: any key skips the splash; `s` syncs, `b` builds, `r` runs and `d`
refreshes dependencies for the selected target; `t` opens the target drawer;
`R` opens the device drawer and refreshes devices and AVDs on Android, or
rechecks the environment inside the Environment drawer; `e` toggles the
environment checklist; `↑`/`↓` move a drawer selection or scroll Output, and
`PgUp`/`PgDn`/`Home`/`End` page or jump through drawers, Environment or Output;
`enter` confirms a drawer selection; `l` toggles fullscreen Output; `u` copies
the update command when a newer release is available; `M` toggles completion
sounds; `esc` cancels a running
task, closes fullscreen Output or a drawer, or stops a running desktop app;
`q` quits when no task is running and is ignored during a task; `ctrl+c`
cancels a running task or quits.

Set `LLP_DEBUG=/tmp/llp.log` to write a debug log of startup and task events. On
Windows set it in the same terminal before launching:

```powershell
$env:LLP_DEBUG = "$env:USERPROFILE\llp.log"
lightlaunchpad
```

## Build from source

```sh
make run           # run from source
make build         # build to bin/lightlaunchpad
make install       # install to ~/.local/bin/lightlaunchpad
make build-linux   # cross-compile to bin/lightlaunchpad-linux-amd64
```

Local builds without a release tag report `dev (<commit hash>)` as their
version and skip the update check. Building at an exact `vX.Y.Z` tag injects the
release version; `make dist` and `make release` describe the release flow in
[docs/releasing.md](docs/releasing.md).

Manual cross-compile from macOS:

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -o bin/lightlaunchpad-linux-amd64 ./cmd/lightlaunchpad

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -o bin/lightlaunchpad-windows-amd64.exe ./cmd/lightlaunchpad
```

## Releasing

Repository maintainers: see [docs/releasing.md](docs/releasing.md) for the local
release flow, versioning rules and the post-release checklist. Releases are
built and published locally; GitHub Actions are not used.

Product specs and roadmap live in [docs/specs](docs/specs).
