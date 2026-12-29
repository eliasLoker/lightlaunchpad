# Run Specification

Feature spec for the Run action. Shared UI and interaction rules live in
[common.md](common.md); product scope lives in [roadmap.md](roadmap.md);
deferred work lives in [backlog.md](backlog.md).

## Scope

- Run is the last stage of the pipeline and operates on the selected launch
  target from the context bar and the selected row in the Run panel.
- It installs and launches the selected Android application variant on a
  connected device or on an AVD started from the Run panel.
- Device state is streamed by a long-lived `adb track-devices` process; the
  device and AVD lists are refreshed on focus, on manual `R`, and after any
  run/start action completes.
- No project files are modified and no config file is added.
- v1 runs Android application modules. Desktop modules show an unsupported
  message.

## Preconditions

- Android project root, `gradlew`, JDK, Android SDK and `adb` are required; see
  the resolution rules in [common.md](common.md).
- Discovery happens only inside Sync. Before the first successful discovery Run
  explains `Sync first to discover the project`.
- The selected target must be a discovered Android application module with a
  discovered variant.
- A connected device or a stopped AVD must be selected. Starting a stopped AVD
  also requires `emulator`.
- An `unauthorized` device explains that the debugging prompt must be accepted;
  an `offline` device is shown as offline and cannot be launched.
- When a precondition is missing, pressing `r` or `enter` in the Run panel
  explains the reason instead of starting the action.

## Run panel

- The panel lists connected devices and stopped AVDs. Connected devices come
  first, then stopped AVDs.
- Device rows render their state explicitly:
  - ready emulator: `<AVD name or serial> (emulator)`;
  - ready physical device: `<serial> (ready)`;
  - `unauthorized`: `<name> (unauthorized) · accept the debugging prompt`;
  - `offline`: `<name> (offline)`;
  - stopped AVD: `<name> (AVD)`.
- A running emulator is matched to its AVD name with
  `adb -s <serial> emu avd name` and that AVD is removed from the stopped AVD
  list.
- With exactly one online device it is selected by default, so a single `r`
  launches immediately. A manual selection is kept across refreshes while the
  item still exists.
- The panel shows the action stage while running (`Starting AVD…`,
  `Waiting for boot…`, `Installing…`, `Launching…`), then `✓ Launched ·
  <duration>`, `✗ <short reason>` with `See Output`, or `■ Canceled`.

## Device and AVD discovery

- Device updates come from `adb track-devices` frames (`<hex4 length>` followed
  by a payload of `serial<TAB>state` lines). The process runs for the whole
  session and restarts on failure.
- Focusing the Run panel, pressing `R` while it is focused, and completing any
  run/start action trigger a snapshot refresh (`adb devices`), an AVD refresh
  (`emulator -list-avds`, falling back to AVD files under `~/.android/avd`),
  and resolution of unknown emulator AVD names.
- There is no periodic polling for device changes.

## Action

- `r` from anywhere and `enter` in the Run panel start the action for the
  selected row.
- Selecting an online device installs and launches immediately.
- Selecting a stopped AVD starts `emulator -avd <name>`, waits for the emulator
  to appear in `adb devices`, resolves its AVD name, and waits until
  `adb -s <serial> shell getprop sys.boot_completed` returns `1`.
- The target device is revalidated before install and again before launch. A
  vanished, unauthorized or offline device fails cleanly with the reason in the
  Run panel and full detail in Output.
- Install runs `./gradlew :<module>:install<Variant> --console=plain`; output
  streams into Output and `What went wrong` is highlighted.
- The `applicationId` is read from
  `<module>/build/outputs/apk/.../output-metadata.json`, preferring the metadata
  whose `variantName` matches the selected variant.
- The launch component is resolved with `adb -s <serial> shell cmd package
  resolve-activity --brief -a android.intent.action.MAIN -c
  android.intent.category.LAUNCHER <applicationId>`, then launched with
  `adb -s <serial> shell am start -n <component>`.
- Cancelling kills the current Gradle process group and, while an AVD is
  starting, the emulator process group. An emulator that finished booting is
  left running.

## Screen

```
┌─ Run ──────────────────────┐
│ ▸ Pixel 8 (emulator)       │
│   Pixel 6a (unauthorized)  │
│   Medium Phone (AVD)       │
│ ✓ Launched · 1.5s          │
└────────────────────────────┘
```

## Architecture notes

- The run engine lives in `internal/run`, free of UI imports and
  unit-testable: device parsing, `track-devices` frame decoding, AVD discovery,
  `applicationId` lookup, install and launch, and AVD boot waiting.
- Side effects go through `tea.Cmd` and messages; one task at a time.
- The device tracker is a long-lived helper process; its stream drives device
  state and is restarted on failure.
- Run state is separate from Sync and Build state.
