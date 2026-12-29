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

- **Header** — when a newer release is known, the title row shows a badge
  `↑ vX.Y.Z` after the app name in the accent color. The version row keeps
  showing the running version.
- **Footer** — while an update is available, the dashboard footer includes
  `u copy update` ahead of the other optional hints. On narrow terminals it is
  kept together with `l output` and `q quit`, dropping less important hints
  first.
- The footer hint and the header badge are absent in fullscreen Output and
  Setup views; the badge remains visible whenever the dashboard header is
  visible, including after returning from those views.
- No modal dialog and no blocking prompt: following the shared UI principles,
  the dashboard stays usable and the update offer is additive.

## Copying the update command

Pressing `u` in the dashboard while an update is available:

- sets the clipboard to the install command through Bubble Tea's OSC 52
  clipboard support, so it works over SSH and inside terminal multiplexers that
  allow clipboard access;
- appends `Update to vX.Y.Z: <command>` and `Copied update command to
  clipboard` to the Output panel, so the command can also be selected manually
  when the terminal or terminal multiplexer blocks clipboard writes.

The command is always:

```sh
curl -fsSL https://raw.githubusercontent.com/eliasLoker/lightlaunchpad/main/install.sh | sh
```

The same installer is used for a fresh install and for an update: it downloads
the latest release for the current platform, verifies the SHA-256 checksum and
replaces the binary in `~/.local/bin`. The user runs the command in a terminal
and restarts LightLaunchpad.

Pressing `u` when no update is available does nothing and does not modify
Output. While a task is running, action keys including `u` are locked.

## Tests

- `internal/update` unit-tests semver comparison, release lookup parsing,
  availability decisions and error cases against a local HTTP server.
- `internal/ui` unit-tests the badge, footer hint placement and width limits,
  the `u` key output and clipboard command, dev-build skipping and release-build
  enabling.
