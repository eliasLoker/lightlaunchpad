# Run Specification

Feature spec for the Run action. Shared UI and interaction rules live in
[common.md](common.md); product scope lives in [roadmap.md](roadmap.md);
deferred work lives in [backlog.md](backlog.md).

## Scope

- Run is the last stage of the pipeline and operates on the selected launch
  target and the selected device or AVD.
- It installs and launches the selected Android application variant on a
  connected device or on a stopped AVD started from the device drawer, or
  launches a desktop target as a background app session.
- Device state is streamed by a long-lived `adb track-devices` process; the
  device and AVD lists are refreshed when the device drawer opens, on `R`, and
  after any run/start action completes.
- No project files are modified and no config file is added.
- Desktop targets run as a `java` process launched from the resolved desktop
  main class and runtime classpath. The launcher uses the JDK reported by the
  desktop compile toolchain, falling back to the detected JDK, so projects with
  a `jvmToolchain` different from `JAVA_HOME` still start. The process is
  detached from the launch task so the screen stays usable, its exit status is
  shown, and `esc` stops it.

## Preconditions

- Project root, `gradlew` and JDK are required. Android targets also require the
  Android SDK and `adb`; desktop targets do not require the SDK, `adb`, a
  device or an AVD. See the resolution rules in [common.md](common.md).
- Discovery happens only inside Sync. Before the first successful discovery Run
  is not offered; pressing `r` explains `Sync must discover the project first`.
- The selected target must be a discovered Android application target with a
  discovered variant, or a discovered desktop target.
- A connected ready device or a stopped AVD must be selected. Starting a stopped
  AVD also requires `emulator`.
- An `unauthorized` device explains that the debugging prompt must be accepted;
  an `offline` device is shown as offline and cannot be launched.
- When a precondition is missing, pressing `r` expands readiness with the reason
  and fix instead of starting the action.

## Run selection and the device drawer

- For Android targets, `r` launches immediately when there is exactly one ready
  device. A ready device selected manually in the drawer is also remembered, so
  a later `r` launches on it.
- With several ready devices and no valid manual selection, or with no valid
  selection at all, `r` opens the device drawer instead of launching. Opening the
  drawer for Run with no ready devices shows the notice
  `No ready device — start an AVD or connect a device`. Readiness and the Run
  tile match the device `r` will launch (`● RUN <device>`, `! RUN choose device`,
  `! RUN no ready device` or `✗ RUN no device`).
- `R` on the main screen for an Android target always opens the device drawer
  and refreshes devices and AVDs. `t`, `e`, `l`, `Esc` and navigation keys still
  work from the drawer. For desktop targets `R` and the device drawer are not
  available and no Android controls are shown.
- The drawer is titled `Devices`; it replaces the action bar and readiness area
  and keeps Output visible underneath. Opening it starts a snapshot refresh.
  Device order is ready devices first, then stopped AVDs; running emulators are
  deduplicated against AVD names and unknown AVD names are resolved.
- Device rows render their state explicitly:
  - ready emulator: `● <AVD name or serial> (emulator)`, with `· selected` for
    the remembered selection;
  - ready physical device: `● <serial> (ready)`;
  - `unauthorized`: `! <name> (unauthorized) · accept the debugging prompt`;
  - `offline`: `✗ <name> (offline)`;
  - other state: `? <name> (<state>)`;
  - stopped AVD: `◌ <name> (AVD) · stopped · enter starts it`.
- `↑`/`↓` and `PgUp`/`PgDn`/`Home`/`End` move the cursor; `R` refreshes inside
  the drawer. `enter` on a ready device makes it the manual selection and closes
  the drawer; `r` then launches on it. `enter` on a stopped AVD selects it,
  closes the drawer and starts it immediately. `enter` on unauthorized or
  offline devices keeps the drawer open with an explanatory notice
  (`Unauthorized — accept the USB debugging prompt on the device`,
  `Offline — restart the emulator, then press R to refresh`) and does not
  launch. With no devices or AVDs the drawer shows `No devices or AVDs` and a
  hint to connect a device or start an emulator, then press `R`.
- A manual selection is kept across refreshes while the item still exists.
  Opening the device drawer positions the cursor on the remembered selection.
- Readiness shows the action stage while running (`Preparing`, `Starting AVD`,
  `Waiting for boot`, `Installing`, `Launching`, `Running`) with elapsed time,
  then `● RUN launched <duration>`, `✗ RUN failed` with `Run: <short reason>`, or
  `■ RUN cancelled`; the Run tile mirrors `running…`, `✓ launched`, `✗ failed` and
  `■ cancelled`. A failed run points to Output for the full log. Successful
  launch and launch failure play the corresponding completion sound;
  cancellation and stopping are silent. See [common.md](common.md).

## Device and AVD discovery

- Device updates come from `adb track-devices` frames (`<hex4 length>` followed
  by a payload of `serial<TAB>state` lines). The process runs for the whole
  session and restarts on failure.
- Opening the device drawer, pressing `R` in it, and completing any run/start
  action trigger a snapshot refresh (`adb devices`), an AVD refresh
  (`emulator -list-avds`, falling back to AVD files under `~/.android/avd`), and
  resolution of unknown emulator AVD names.
- There is no periodic polling for device changes.

## Desktop action

- `r` resolves the desktop main class and runtime classpath through a generated
  Gradle init script, compiles the target's main classes, then starts the app as
  a background `java -cp ... <mainClass>` process.
- Once the app process starts, the launch task finishes, the success completion
  sound plays and the screen becomes usable again. The process continues in the
  background and reports normal exit, failure with a short reason, or
  cancellation; those later outcomes are silent.
- While the desktop app runs, the Run tile becomes `Stop app` with the `esc`
  keycap and status `● running`; Sync, Build and Run-to-start remain available,
  and readiness shows `● RUN running`. `esc` stops the app's process group and
  the Run slot returns to `Run`. Pressing `r` while the app runs reports
  `Desktop app is already running` and does not start a second session.
- On exit the Run tile shows `✓ exited` and readiness `● RUN exited <duration>`;
  on failure `✗ failed` and `✗ RUN failed` with `Run: <reason>`; after stopping
  `■ cancelled` and `■ RUN stopped`. Desktop screens never show the device
  drawer, `R device` or Android checks.
- Desktop output streams into Output and is not blocked by the background app.

## Action

- Selecting an online device installs and launches immediately.
- Selecting a stopped AVD starts `emulator -avd <name>`, streams its stdout
  and stderr into Output while waiting for boot, waits for the emulator to
  appear in `adb devices`, resolves its AVD name, and waits until
  `adb -s <serial> shell getprop sys.boot_completed` returns `1`.
- The target device is revalidated before install and again before launch. A
  vanished, unauthorized or offline device fails cleanly with the reason in
  readiness and full detail in Output.
- Install runs `./gradlew :<module>:install<Variant> --console=plain`; output
  streams into Output and `What went wrong` is highlighted.
- The `applicationId` is read from
  `<module>/build/outputs/apk/.../output-metadata.json`, preferring the metadata
  whose `variantName` matches the selected variant.
- The launch component is resolved with `adb -s <serial> shell cmd package
  resolve-activity --brief -a android.intent.action.MAIN -c
  android.intent.category.LAUNCHER <applicationId>` and the resolved component
  is written to Output, then launched with
  `adb -s <serial> shell am start -n <component>`.
- Cancelling kills the current Gradle process group and, while an AVD is
  starting, the emulator process group. An emulator that finished booting is
  left running.

## Screen

```
├─ Devices ────────────────────────────────────────────────────────────────────┤
│   › ● Pixel_8_API_34 (emulator) · selected                                   │
│     ● R58M12345 (ready)                                                      │
│     ! Pixel 6a (unauthorized) · accept the debugging prompt                  │
│     ◌ Medium_Phone (AVD) · stopped · enter starts it                         │
├─ Output ─────────────────────────────────────────────────────────────────────┤
│   $ ./gradlew :app:installDebug --console=plain                              │
```

The device drawer replaces the action bar and readiness area while open; the
main screen shows the selected device in readiness and on the Run tile.

## Architecture notes

- The run engine lives in `internal/run`, free of UI imports and
  unit-testable: device parsing, `track-devices` frame decoding, AVD discovery,
  `applicationId` lookup, install and launch, and AVD boot waiting.
- The generated desktop info task disables the configuration cache and parallel
  project execution so projects that enable either still run it.
- Side effects go through `tea.Cmd` and messages; one task at a time.
- The device tracker is a long-lived helper process; its stream drives device
  state and is restarted on failure.
- Run state is separate from Sync and Build state.
