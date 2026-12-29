# UI Simplification Spike (S0)

Status: S0 Done. Reviewed in a real terminal on 2026-12-30; this prototype is
the approved visual reference for the UI migration.

Throwaway Bubble Tea prototype for the single-frame TUI. It uses only fake data
and fake task timers; it does not import `internal/...` and is not production
code. This is a separate Go module, so root `go test ./...` does not include it.
Remove it before merging the UI migration.

## Run

```sh
cd spikes/ui-simplification
go run .                         # starts with "steady"
go run . --scenario first-run
go run . --scenario desktop-running
go run . --list
```

The terminal title shows the active scenario name.

## Prototype-only scenario keys

- `1`..`9` switch directly to a scenario
- `n` / `p` next / previous scenario

| # | Scenario | What it exercises |
|---|----------|-------------------|
| 1 | `first-run` | Sync only before discovery, readiness explanation, no Output region |
| 2 | `steady` | Ready Android target, one device, update badge, compact Output |
| 3 | `sync-running` | Live Sync phases, streaming Output, task lock, `esc` cancel |
| 4 | `build-failure` | Failed Build, expanded Output with highlighted `What went wrong`, readiness fix |
| 5 | `desktop-running` | Desktop target: `R device` and Android checks hidden, Run slot is `esc Stop app` |
| 6 | `no-devices` | Run blocked; press `r` to expand the reason and fix |
| 7 | `multiple-devices` | Run opens the device drawer instead of launching immediately |
| 8 | `missing-jdk` | Sync unavailable; reason and fix shown, `e` opens Environment with JDK failure |
| 9 | `no-launchable` | Sync finished with no launchable target; explicit recovery state |

## Real product keys to exercise

- `s` Sync, `b` Build, `r` Run, `d` Refresh dependencies
- `t` target drawer, `R` device drawer and refresh (or Environment recheck inside Environment), `e` Environment
- `l` full-screen Output (also works from a drawer), `u` copy update command
- arrows / `pgup` / `pgdown` / `home` / `end` scroll Output or drawers
- `enter` activates the highlighted row in a drawer
- `esc` order: cancel task → close full-screen → close drawer / Environment → stop desktop app
- `q` quit while idle, `ctrl+c` cancel task or quit while idle

## Visual direction

- Blue is the neutral structural and primary-action color.
- Orange marks active/running state, selection, updates and warnings.
- Green is reserved for success; red is reserved for errors and blockers.
- Wide and tall terminals show large four-row action tiles; narrow or short
  terminals switch to filled compact buttons.
- Compact Output is anchored just above the footer like a console pane.
- The centered brand header shows the Android-head logo, LightLaunchpad title,
  app version, project path, target badge and update badge. On short terminals
  it collapses to a centered one-line brand/path/version header.

## Decisions closed in S0

The full record lives in `docs/ui-simplification.md` under "Decisions closed in
S0"; this prototype is the reference implementation of those choices.

- Branded centered header: full five-row block at height 20+, medium four-row
  block at height 13-19 and content width 24+, otherwise a compact centered
  line; hidden on very short terminals to keep actions and blockers visible.
- Action tiles: four-row tiles at height 16+ and content width 72+, otherwise
  filled flow-wrapped compact buttons.
- Footer: one hint row plus divider when inner height is at least 9; hint
  priority update/log/esc, quit, target/device/env, then action hints.
- Compact Output: last two lines anchored just above the footer; expanded and
  failed Output take the remaining body; success collapses only while the user
  follows the tail.
- Selection drawers replace the action bar and readiness area; Environment
  keeps the actions and replaces readiness. Output remains visible underneath.
- Drawers keep at least two or three Output rows when Output is visible.
- Prototype version is fake `v0.3.2`; production uses `version.Label()`.
