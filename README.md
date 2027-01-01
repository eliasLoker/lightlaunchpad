# LightLaunchpad

A terminal launchpad for AI-first Android and desktop development — a lightweight, keyboard-driven alternative to Android Studio.

- 🔄 **Sync** — single-module and multi-module projects
- 🛠️ **Build** — tracks variants and builds Android and JVM/Compose Desktop targets
- 🚀 **Run** — install and launch on Android devices, emulators or desktop
- 🧪 **Tests** — discover and run host JVM Gradle test tasks
- 📱 **Device screenshots** — capture connected Android devices and emulators through `adb`
- 📸 **Preview screenshots** — Compose `@Preview` captures through Android CLI
- ✨ **Create** — an Android project from Android CLI templates when launched in an empty folder

<p align="center">
  <img src="docs/screenshots/splash_screen.png" alt="Splash screen" width="49%" />
  <img src="docs/screenshots/main_screen.png" alt="Main screen" width="49%" />
</p>
<p align="center">
  <img src="docs/screenshots/cli_screen.png" alt="Android CLI" width="49%" />
  <img src="docs/screenshots/creating_screen.png" alt="Create project" width="49%" />
</p>

https://github.com/user-attachments/assets/8e2dd2b3-5d66-4baf-ad8d-3ba5dfb8dacf

## Latest release

[![Latest release](https://img.shields.io/github/v/release/eliasLoker/lightlaunchpad?style=flat-square&label=release&color=7ed09a&labelColor=0a0a0a&logo=github&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

[![macOS arm64](https://img.shields.io/badge/macOS-arm64-0a0a0a?style=flat-square&logo=apple&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Linux x86_64 / arm64](https://img.shields.io/badge/Linux-x86__64%20%2F%20arm64-0a0a0a?style=flat-square&logo=linux&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)
[![Windows x86_64 / arm64](https://img.shields.io/badge/Windows-x86__64%20%2F%20arm64-0a0a0a?style=flat-square&logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0iI2ZmZiI+PHBhdGggZD0iTTAgMy40NDlMOS43NSAyLjF2OS40NTFIMG0xMC45NDktOS42MDJMMjQgMHYxMS40SDEwLjk0OU0wIDEyLjZoOS43NXY5LjQ1MUwwIDIwLjY5OU0xMC45NDkgMTIuNkgyNFYyNGwtMTIuOS0xLjgwMSIvPjwvc3ZnPg==&logoColor=white)](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

[Download the latest release](https://github.com/eliasLoker/lightlaunchpad/releases/latest)

## Requirements

- macOS arm64, Linux x86_64/arm64, or Windows x86_64/arm64 to run the prebuilt binaries
- Go 1.27 or newer, to build from source
- A JDK available through `JAVA_HOME` or `java` on `PATH`; the project's Gradle setup chooses the version it needs
- Gradle 8.0 or newer through the project's wrapper
- Android targets: Android Gradle Plugin 8.0 or newer and the Android SDK for the project's compile SDK
- Device screenshots (optional): `adb` and a ready device or emulator; without `adb` the `ADB tools` screen explains how to install it
- Compose preview screenshots (optional): Android CLI (`android`) with preview support; without it the `Android CLI` screen explains how to install or upgrade it
- Desktop targets: a JVM `application` or Compose Desktop setup; desktop targets do not require the Android SDK, `adb`, a device or an AVD
- Windows: Windows Terminal is required for the TUI

## Install

The installers download the latest release for your platform, verify its SHA-256 checksum, and install `lightlaunchpad` to `~/.local/bin` on macOS and Linux or `%LOCALAPPDATA%\Programs\lightlaunchpad` on Windows. On Windows the directory is also added to the user `PATH`.

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

Windows, in PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
```

Set `INSTALL_DIR` to install elsewhere on macOS or Linux. Open a new terminal after installing on Windows.

Windows release zips also include `install.ps1` and `checksums.txt` for offline installs:

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1 -Archive .\lightlaunchpad_<version>_windows_<arch>.zip
```

## Update

Release builds check the latest GitHub release on startup. When a newer version exists, the header shows a badge such as `↑ v0.0.2`, and pressing `u` copies the update command to the clipboard. Run the installer for your platform to update:

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

Windows, in PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
```

Restart LightLaunchpad after updating. Updates are never applied automatically, the check is skipped in local development builds, and network failures are ignored silently. See [docs/specs/update.md](docs/specs/update.md) for the exact behavior.

The macOS arm64 build and the Windows x86_64 build in Windows Terminal have been verified manually. Linux x86_64/arm64 and Windows arm64 builds are produced from macOS but have not been verified on real hardware yet.

## Usage

Run from the project root containing `settings.gradle` or `settings.gradle.kts`:

```sh
cd path/to/project
lightlaunchpad
```

Started in an empty folder, LightLaunchpad offers to create an Android project from Android CLI templates instead of the dashboard.

Before the first Sync the screen offers Sync and explains what is missing if the project is not ready. After Sync, `s` syncs the selected target, `b` builds it, `r` runs it, and `d` refreshes its dependencies. `t` opens the target drawer to switch between modules, Android variants and desktop targets, and `R` opens the device drawer to pick a device or AVD. `e` toggles the environment checklist, `l` toggles fullscreen Output, and `esc` cancels a running task. Completion sounds can be toggled for the session with `M`.

After the first Sync, `T` opens the `Tests` page. It discovers host JVM Gradle test tasks per module and shows one tab per distinct task name when more than one exists. Move through suites with `↑`/`↓`, run the selected suite with `enter`, or run every suite on the active tab with `a`; `R` rescans test tasks without another Sync, and `l` opens the shared full-screen Output. The page is grouped by module, keeps per-tab results and selection in session, and shows discovery failures without hiding suites from other modules. It relies only on Gradle test tasks, not on test class names or conventions. See [docs/specs/tests.md](docs/specs/tests.md) for details.

For projects with Android modules, `a` opens `ADB tools`, where `Screenshots` captures the resolved ready device or emulator with `adb` and opens the folder with the PNG in the system file manager; `o` reopens it. Device selection reuses Run's state, and `R` refreshes `adb`, devices and AVDs. Screenshots are saved outside the project and are not pruned. `adb` is optional and never blocks Sync, Build or Run. See [docs/specs/adb-tools.md](docs/specs/adb-tools.md) for details.

Also for projects with Android modules, `c` opens `Android CLI`, where `Screenshots` lists Compose `@Preview` functions across the project. Press `enter` on a preview to render it with Android CLI and open the folder with the generated PNGs; `o` reopens a cached folder. Android CLI is optional and never blocks Sync, Build or Run. See [docs/specs/screenshots.md](docs/specs/screenshots.md) for details.

## Build from source

```sh
make run           # run from source
make build         # build to bin/lightlaunchpad
make install       # install to ~/.local/bin/lightlaunchpad
make build-linux   # cross-compile to bin/lightlaunchpad-linux-amd64
```

Local builds without a release tag report `dev (<commit hash>)` as their version and skip the update check. Building at an exact `vX.Y.Z` tag injects the release version; `make dist` and `make release` describe the release flow in [docs/releasing.md](docs/releasing.md).

Cross-compile from macOS for any supported target (`darwin/arm64`, `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`):

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -o bin/lightlaunchpad-linux-amd64 ./cmd/lightlaunchpad

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -o bin/lightlaunchpad-windows-amd64.exe ./cmd/lightlaunchpad
```

`make dist` builds the release archives for all supported platforms.

### Debug log

Set `LLP_DEBUG=/tmp/llp.log` to write a debug log of startup and task events. On Windows, set it in the same terminal before launching:

```powershell
$env:LLP_DEBUG = "$env:USERPROFILE\llp.log"
lightlaunchpad
```

## Stack

- Go
- Bubble Tea v2 — TUI
- Lip Gloss v2 — styling

## Releasing

Repository maintainers: see [docs/releasing.md](docs/releasing.md) for the local release flow, versioning rules and the post-release checklist. Releases are built and published locally; GitHub Actions are not used.

Product specs and roadmap live in [docs/specs](docs/specs).
