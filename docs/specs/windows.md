# Windows Support

Implementation and verification record for running LightLaunchpad on Windows.
Windows uses `gradlew.bat` through `cmd.exe`, resolves `.exe` tools and the
`%LOCALAPPDATA%` SDK, cancels process trees with Job Objects, starts detached
launchers in their own process group, and ships a zip with `install.ps1`. The
work below covers the runtime adaptation, verification and documentation.

This file is the checklist for the task. A new agent should read it first,
continue from the first task whose status is not `done`, and update the status
in both the summary table and the task itself. Keep all repository content in
English.

## Conventions

- Task statuses: `pending`, `in-progress`, `blocked`, `done`.
- `W8` requires the owner's manual check on a real Windows machine and an
  explicit approval in chat. Agents must not mark `W8` or `W9` done on their
  own.
- Windows testing needs no Microsoft account, no internet and no admin rights:
  the build is produced on macOS, copied on a USB stick, and run from
  PowerShell. All code changes must keep `GOOS=windows GOARCH=amd64
  CGO_ENABLED=0 go build ./...` and `go test ./...` passing on macOS.
- Product behavior and UI rules live in [common.md](common.md); feature specs
  live in `sync.md`, `build.md`, `run.md` and `update.md`. This spec only
  covers the platform adaptation.

## Summary

| ID | Task | Status |
|----|------|--------|
| W1 | Gradle wrapper on Windows | done |
| W2 | Environment detection on Windows | done |
| W3 | Process-tree cancellation on Windows | done |
| W4 | Detached launch on Windows | done |
| W5 | Windows-compatible tests | done |
| W6 | Diagnostics and debug logging | done |
| W7 | Windows install artifact script | done |
| W8 | Manual verification on Windows (owner approval) | done |
| W9 | Documentation update | done |

## Supported setup

- Windows x64 is verified on a real Windows laptop in Windows Terminal:
  installation, environment detection, Sync, Build, Run on an emulator and the
  diagnostics log. Windows ARM64 and Linux ARM64 artifacts are built from macOS
  but have not been verified on real hardware.
- **Windows Terminal is required for the TUI on Windows.**
- Online install and update use the same PowerShell command:

  ```powershell
  powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
  ```

  It installs to `%LOCALAPPDATA%\Programs\lightlaunchpad` and adds that
  directory to the user `PATH` without administrator rights.
- Offline install takes a release zip (`lightlaunchpad_<version>_windows_<arch>.zip`)
  and the extracted `install.ps1`:

  ```powershell
  powershell -ExecutionPolicy Bypass -File .\install.ps1 -Archive .\lightlaunchpad_<version>_windows_<arch>.zip
  ```

  The zip contains `lightlaunchpad.exe`, `install.ps1` and `checksums.txt`;
  `-Checksums` optionally verifies the zip against the release's outer
  `checksums.txt`. The installer verifies the contents offline.
- Set `LLP_DEBUG` before launching to collect a log, for example
  `$env:LLP_DEBUG = "$env:USERPROFILE\llp.log"`. Startup writes the version, OS
  and resolved tool paths, and panics write their stack trace to the log.
- Completion sounds on Windows are a known gap and are tracked in
  [backlog.md](backlog.md).

## W1 — Gradle wrapper on Windows

**Status:** done

`internal/android/detect.go` resolves only the `gradlew` shell script and checks
the `0o111` executable bit, which is not meaningful on Windows. Projects can be
driven by the wrapper batch file instead.

- Resolve `gradlew.bat` on Windows (`gradlew` on other systems); skip the
  executable-bit check on Windows.
- Start the wrapper through `cmd.exe /c` on Windows so arguments are passed
  correctly to the batch file. Centralize this in one helper used by sync,
  build and run.
- Keep the existing non-Windows behavior unchanged.
- Acceptance: unit tests cover Windows resolution and the command used to
  start the wrapper; `gradlew.bat` is not started directly.
- Files: `internal/android/detect.go`, `internal/sync/engine.go`,
  `internal/build/build.go`, `internal/run/launch.go`,
  `internal/run/desktop.go`, `internal/runner/runner.go`, related tests.

## W2 — Environment detection on Windows

**Status:** done

Small gaps in detection that would make a clean Windows machine fail:

- Default SDK directory on Windows is `%LOCALAPPDATA%\Android\Sdk`; the current
  non-darwin fallback points at `%USERPROFILE%\Android\Sdk`.
- `sdk.dir` in `local.properties` is escaped on Windows (`C\:\\Users\\...`);
  unescape it before checking the directory.
- `adb` and `emulator` in the SDK are `adb.exe` and `emulator.exe`; resolve the
  `.exe` names on Windows and do not require the executable bit there.
- JDK `java` path in `internal/ui/run_view.go` needs the `.exe` suffix on
  Windows.
- Environment overrides (`setEnv`) should match variable names
  case-insensitively on Windows (`Path` vs `PATH`).
- Acceptance: unit tests for the Windows defaults and escaping; detection on a
  real Windows machine finds SDK, JDK, `adb` and `emulator`.

## W3 — Process-tree cancellation on Windows

**Status:** done

`internal/runner/proc_other.go` kills only the root process. On Windows
`gradlew.bat` starts `cmd.exe` → `java`, and the emulator starts child
processes; cancelling a build or run would leave them alive.

- Add a Windows implementation (`proc_windows.go`, build tag `windows`) that
  puts the session into a Job Object and terminates the whole job on cancel.
  Use `golang.org/x/sys/windows` (new dependency).
- Keep the Unix build-tagged behavior unchanged; the existing fallback stays for
  other non-Unix targets if needed.
- Make the cancel grace period behave sensibly without POSIX signals.
- Acceptance: cancelling a build/run on Windows leaves no `java`/`gradle`/emulator
  processes behind; `go vet ./...` and tests pass on macOS.

## W4 — Detached launch on Windows

**Status:** done

`startDetached` in `internal/androidcli/open_windows.go` starts a child that
stays attached to the TUI console.

- Start the child in its own process group / detached state
  (`CREATE_NEW_PROCESS_GROUP`, `DETACHED_PROCESS` or equivalent) on Windows.
- Acceptance: opening the preview folder and other detached launches keep
  working after LightLaunchpad exits.

## W5 — Windows-compatible tests

**Status:** done

Six test files build fake `#!/bin/sh` scripts and will not run on Windows:
`internal/build`, `internal/run/{commands,tracker,launch}`, `internal/sync`,
`internal/androidcli/scan_test.go`.

- Replace shell fakes with small Go helper programs where it is cheap, or skip
  those tests on Windows with a clear skip reason.
- Acceptance: `go test ./...` passes on macOS and on Windows (with skips
  allowed); no test depends on a POSIX shell on Windows.

## W6 — Diagnostics and debug logging

**Status:** done

Debugging has to work from logs copied back on a USB stick, since a panic
printed to a closing console window is lost.

- Write version, OS and resolved tool paths to the `LLP_DEBUG` log at startup.
- Recover panics in `main`, write the stack trace to the log file (or stderr
  when no log is configured), and exit with a non-zero code.
- Keep `LLP_DEBUG` behavior unchanged on other platforms.
- Acceptance: a forced panic produces a log entry with stack trace when
  `LLP_DEBUG` is set.

## W7 — Windows install artifact script

**Status:** done

Final code task. Produce a copyable file that installs LightLaunchpad on
Windows without admin rights, internet access or an account, and install it on
the test laptop with one command.

- Extend `scripts/build.sh` with a `windows/amd64` target that builds
  `lightlaunchpad.exe` with the same ldflags and packages a zip archive
  containing the executable, `install.ps1` and `checksums.txt`.
- Add `install.ps1`: take the local zip (and optionally a local checksum file),
  verify the archive, extract to `%LOCALAPPDATA%\Programs\lightlaunchpad`, and
  add that directory to the user `PATH` without admin rights. It must work
  offline.
- Update the install/update command in `internal/update` and
  `internal/ui/update.go` to be chosen per OS so the copied command works on
  Windows. Keep `install.sh` behavior for macOS/Linux.
- Keep the release script aware of the new archive (upload zip alongside tar.gz).
- Acceptance: running the build script on macOS produces the zip; installed
  from PowerShell on Windows with
  `powershell -ExecutionPolicy Bypass -File .\install.ps1 -Archive .\lightlaunchpad_<version>_windows_amd64.zip`,
  and `lightlaunchpad` starts from a new terminal.

The build later added `windows/arm64` and `linux/arm64` targets. The Windows
installer selects `amd64` or `arm64` from the Windows architecture when
downloading online; offline installs use the archive passed with `-Archive`.

## W8 — Manual verification on Windows (owner approval)

**Status:** done

The owner takes the artifact from W7 on a USB stick to a Windows laptop and
checks: install and start, environment detection, sync, build, run on device
and emulator, desktop target, preview opening, cancellation leaving no
processes, TUI rendering in Windows Terminal, and logs collected with
`LLP_DEBUG`.

- Agent prepares the artifact and a short checklist of what to verify and which
  log files to bring back.
- Only the owner marks this done, after explicit approval that everything works
  on Windows. Fix any findings and return to W7 if needed.
- Owner approval: the Windows x64 artifact was verified on Windows and the
  owner approved W8. Completion sounds did not play and remain tracked in
  [backlog.md](backlog.md).

## W9 — Documentation update

**Status:** done

Update `README.md`, this spec and the related feature specs to describe the
supported Windows setup, installation, the terminal requirement (Windows
Terminal), and update the backlog entry about cross-platform opener
verification. Only start after W8 is approved.

Updated `README.md`, `common.md`, `update.md`, `releasing.md`, `backlog.md` and
this spec with the Windows install/update commands, Windows Terminal
requirement, ARM64 artifacts and verification status. The backlog entry now
leaves only the Linux opener unverified.
