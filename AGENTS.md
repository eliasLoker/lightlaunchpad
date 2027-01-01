# AGENTS.md

Guidance for coding agents working on LightLaunchpad.

## Overview

LightLaunchpad is a terminal launchpad for Android and desktop projects: sync, build, install and launch apps without opening Android Studio. It is run from the root of a project containing `settings.gradle` or `settings.gradle.kts`.

v1 scope: any number of modules and launchable targets — Android application modules with build variants discovered from Gradle, JVM/Compose Desktop modules, and mixed Compose Multiplatform modules with both platforms. Do not add iOS support or a config file yet, and do not build abstractions for them in advance.

## Language

All repository content — code, comments, UI strings, docs, commit messages — must be in English.

## Git

Never commit or push without an explicit request from the owner.

## Commands

- `make run` — run from source
- `make build` — build to `bin/lightlaunchpad`
- `make install` — install to `~/.local/bin/lightlaunchpad`
- `go test ./...`, `go vet ./...`, `gofmt -l .`

## Stack

- Go
- Bubble Tea v2 (`charm.land/bubbletea/v2`) — Elm-style TUI (`Init`, `Update`, `View`)
- Lip Gloss v2 (`charm.land/lipgloss/v2`) — styling

Use `charm.land/...` import paths, not `github.com/charmbracelet/.../v2`.

## Architecture

- `cmd/lightlaunchpad` — entry point
- `internal/ui` — Bubble Tea model (`model.go`), dashboard layout (`dashboard.go`), panel rendering (`panel.go`) and styles (`theme.go`)
- `internal/project` — project model (`ProjectModel`: modules, kinds, targets) and selection reconciliation
- `internal/android` — environment detection: project root, Gradle wrapper, JDK, SDK, `adb`, `emulator`
- `internal/sync` — Gradle init script, phase markers and dependency resolution for Android and desktop targets
- `internal/build` — Android assemble and desktop JVM build for the selected target
- `internal/run` — device tracking, AVD discovery/startup, install and launch, desktop app sessions
- `internal/daemon` — stopping project Gradle daemons through the wrapper
- `internal/runner` — shared subprocess streaming and process-group cancellation
- `internal/version` — release `VersionName`/`VersionCode` injected via `-ldflags`, dev fallback from build info
- `internal/sound` — completion sounds (an embedded mouse click and a synthesized laptop-lid thump) and asynchronous playback through the system audio player
- `internal/update` — GitHub latest-release lookup, semver comparison and installer command, free of UI imports
- `scripts/` and `install.sh` — local cross-platform build, release publishing and user installer (no GitHub Actions)
- `docs/specs` — product specs: `common.md` for shared UI and interaction rules, `sync.md` for Sync, `build.md` for Build, `run.md` for Run, `maintenance.md` for action groups, confirmation dialogs and Stop Gradle daemon, `templates.md` for project creation from Android CLI templates, `roadmap.md` for product scope, `backlog.md` for deferred work and known gaps, `update.md` for the update check, `desktop-support.md` for the desktop support plan and task statuses; keep them in sync when behavior changes; `docs/releasing.md` documents the local release flow
- Keep environment detection (`Environment`) separate from the project model (`ProjectModel`: modules, kinds, targets); the sync engine lives in a domain package free of UI imports
- Side effects go through `tea.Cmd` and messages
- Keep domain logic free of UI imports so it can be tested without a terminal
- Keep UI strings out of views: they live in `internal/ui/text_*.go` (`text_common.go`, `text_shell.go`, `text_build.go`, `text_sync.go`, `text_run.go`, `text_environment.go`, `text_output.go`, `text_maintenance.go`), grouped by area so wording can be reviewed and edited in one place; views refer to those constants

## Conventions

- Do not write comments in code; keep code self-explanatory
- Colors and styles live in `theme.go`; no raw colors in views
- Add dependencies deliberately
- Errors carry context and a clear message for the user
- Outside the bottom footer, key designations in UI text are always wrapped in square brackets: `[S]`, `[Enter]`, `[R]`
- Check the TUI in a real terminal; cover pure logic with unit tests
