# Update Check

LightLaunchpad checks for a newer GitHub release once at the start of each
session and offers a copyable terminal command to update. It never downloads or
installs an update by itself.

## When the check runs

- Only in release builds: builds with an injected `vX.Y.Z` version. Development
  builds (`dev ...`) skip the check entirely.
- Once per session, in parallel with startup environment detection. The check
  never blocks the splash, the dashboard or startup checks.
- There is no persistent cache: every session that passes the release check
  makes one unauthenticated request to
  `https://api.github.com/repos/eliasLoker/lightlaunchpad/releases/latest`.
- The request has a short timeout (5 seconds) and is cancelled when the app
  quits.
- Network, HTTP and decoding failures are ignored silently: no message, no
  badge, no delay to the UI.

## Version comparison

The latest release tag (`vX.Y.Z`, with `v` optional) is compared with the
running `VersionName` by numeric semantic version parts. A newer version is
shown only when the latest release is strictly greater than the running
version, for example `0.0.10` is newer than `0.0.9` and `0.1.0` is newer than
`0.0.9`. Draft and pre-release releases are excluded by GitHub's "latest
release" endpoint.

## Presentation

- **Header** — when a newer release is known, the header's reserved centered
  meta row shows an orange `↑ vX.Y.Z` badge next to the target chip; the running version
  keeps showing in the brand block. On compact headers the badge is one of the
  parts of the single-line brand, kept ahead of the target chip when width
  shrinks. The badge is visible whenever the main header is visible, including
  while a drawer or full-screen Output is open; it is hidden only when the
  header itself is collapsed away on very short terminals.
- **Footer** — while an update is available, the footer includes
  `u copy update` with the highest priority alongside `l log` and
  cancel/close/esc. On narrow terminals those stay visible while quit, target,
  device, env and action hints are dropped first.
- Both the badge and the footer hint remain visible in drawers and full-screen
  Output while the header and footer are visible.
- No modal dialog and no blocking prompt: following the shared UI principles,
  the screen stays usable and the update offer is additive.

## Copying the update command

Pressing `u` while idle and an update is available reveals Output if it is
hidden or compact, expands it and follows the tail, then appends
`Update to vX.Y.Z:` and the install command on its own line to Output so the
command can always be selected manually. The copy result is appended after the
command and stays visible in the expanded Output.

The command is copied asynchronously through the first backend that succeeds:

- macOS: `pbcopy`;
- Linux/Wayland: `wl-copy`;
- Linux/X11: `xclip` or `xsel`;
- WSL: `clip.exe`;
- inside tmux: the tmux paste buffer (`load-buffer`), after system backends.

`Copied update command to clipboard` is shown only after a system backend
succeeds; a tmux success names the tmux buffer and the paste shortcut. If no
backend works, the app sends an OSC 52 request to the terminal and says so
without claiming success, with a hint to copy the command from Output via `l`.

The command is chosen for the current OS.

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

Windows PowerShell:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.ps1 | iex"
```

The same installer is used for a fresh install and for an update. On
macOS/Linux it downloads the latest release for the current platform, verifies
the SHA-256 checksum and replaces the binary in `~/.local/bin`. On Windows the
installer picks the release zip for the current architecture, verifies the
archive and its contents, replaces `lightlaunchpad.exe` in
`%LOCALAPPDATA%\Programs\lightlaunchpad` and keeps that directory in the user
`PATH`. The user runs the command in a terminal and restarts LightLaunchpad.

Pressing `u` when no update is available does nothing and does not modify
Output. While a task is running, action keys including `u` are locked.

## Tests

- `internal/update` unit-tests semver comparison, release lookup parsing,
  availability decisions, error cases against a local HTTP server and command
  selection per OS.
- `internal/clipboard` unit-tests backend selection for macOS, Wayland, X11,
  WSL and tmux, fallback on failure and stdin delivery.
- `internal/ui` unit-tests the header badge, footer hint placement and width
  limits, hidden and compact Output reveal, the `u` key output, copy success,
  tmux and fallback messages, dev-build skipping and release-build enabling.
