# Releasing

Releases are built and published locally from macOS. No GitHub Actions workflow
is used; GitHub only hosts the repository, the install scripts and the Releases.

## Versioning

Versions follow semantic versioning `MAJOR.MINOR.PATCH` and live in git tags of
the form `vX.Y.Z`, for example `v0.0.1`. The version inside the binary is not
stored in source: the build scripts inject it from the tag through `-ldflags`.

- `VersionName` comes from the tag without the leading `v`.
- `VersionCode` is the number of commits reachable from `HEAD`; it is computed
  automatically and needs no manual bump.
- Builds without an exact release tag report `dev (<short hash>)`, show no
  leading `v`, and skip the update check.
- The tag must be pushed to `origin` before publishing the release.

The app compares its own `VersionName` with the latest GitHub release tag using
semver ordering, so each new release must have a higher tag than the previous
one.

## One-time setup

- The repository must be public: the app queries the public GitHub API, and
  `install.sh` and `install.ps1` are fetched anonymously from
  `raw.githubusercontent.com`.
- Install and authenticate the GitHub CLI (`gh auth login`) so `make release`
  can create the release. Without it, the script prints the files to upload
  manually.
- The build machine needs `zip` for the Windows archives.
- Builds target macOS arm64, Linux x86_64/arm64 and Windows x64/ARM64. macOS
  x86_64 is not built.

## Release flow

1. Commit the changes and make sure the working tree is clean.
2. Tag the commit and push the tag:

   ```sh
   git tag v0.0.2
   git push origin v0.0.2
   ```

3. Run the release script from the repository root:

   ```sh
   make release
   ```

`scripts/release.sh` checks that the working tree is clean, that `HEAD` is
tagged `vX.Y.Z`, and that the tag exists on `origin`, then:

- calls `scripts/build.sh`, which cross-compiles `darwin/arm64`, `linux/amd64`,
  `linux/arm64`, `windows/amd64` and `windows/arm64` with `CGO_ENABLED=0`,
  `-trimpath` and the injected version; macOS/Linux binaries are packed into
  `tar.gz` archives and Windows binaries into zips containing
  `lightlaunchpad.exe`, `install.ps1` and an internal `checksums.txt`, and
  `dist/checksums.txt` is written for all five archives;
- publishes `dist/*.tar.gz`, `dist/*.zip` and `dist/checksums.txt` with
  `gh release create` under the same tag, with release notes listing the
  install commands.

`make dist` runs only `scripts/build.sh` (it requires the tag or an explicit
`VERSION=X.Y.Z` environment variable) and is useful for inspecting artifacts
before publishing.

Expected artifacts for `v0.0.2`:

- `dist/lightlaunchpad_0.0.2_darwin_arm64.tar.gz`
- `dist/lightlaunchpad_0.0.2_linux_amd64.tar.gz`
- `dist/lightlaunchpad_0.0.2_linux_arm64.tar.gz`
- `dist/lightlaunchpad_0.0.2_windows_amd64.zip`
- `dist/lightlaunchpad_0.0.2_windows_arm64.zip`
- `dist/checksums.txt`

Each Unix archive contains a single executable named `lightlaunchpad` at its
root, which is the layout `install.sh` expects. Each Windows zip contains
`lightlaunchpad.exe`, `install.ps1` and its internal `checksums.txt`, which is
the layout `install.ps1` expects. `dist/checksums.txt` contains the hashes of
all five archive files.

## Publishing without `gh`

If `gh` is missing or not authenticated, run `make dist` and upload the files
from `dist/` to a GitHub Release for the pushed tag through the web interface.
The release must not be a draft and must not be marked as a pre-release:
`/releases/latest` ignores both, and the update check relies on it.

## Post-release checklist

- Verify the release on GitHub has the tag, all five archives and
  `checksums.txt`, and is neither a draft nor a pre-release.
- Install the new version on macOS with `install.sh` and check that the header
  shows `vX.Y.Z (<commit count>)`.
- Verify the Linux archives on Linux x86_64/arm64 machines: extract them, run
  the dashboard in a real terminal, and exercise Sync, Build and Run.
- Verify the Windows archives on Windows x64/ARM64 in Windows Terminal: install
  with `install.ps1`, run the dashboard and exercise Sync, Build and Run. The
  Windows x64 and macOS arm64 builds have been checked manually; Linux and
  Windows ARM64 builds are not covered by hardware tests yet.
- Confirm the update flow: install the previous version, start it, check that
  the header shows `↑ vX.Y.Z`, press `u`, and run the copied command for the
  current OS; the restarted app should show the new version and no update
  badge.
- Bump the next version tag only after the release is verified.
