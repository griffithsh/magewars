# Making Friends

Status: In progress

## Description

The making friends release is about adding the functionality for everyone to play this. The big goals are different input sources (gamepads and touch screens), and having multiple build artifacts for different systems (notably including a WASM build).

## Out of Scope

- Client/server architecture
- Local multiplayer with splitscreen
- Touch/gamepad shortcuts for dev/debug actions (quick exit, quick reset)
- Mouse or pointing-device input (in gameplay or menus/splash screen)

## Decisions

- **Controller-native input model:** A controller/gamepad is the canonical input scheme; keyboard and touch inputs emulate a controller (no mouse/pointer input, including in menus).
- **Asset packaging:** Embed `magewars.data` via `//go:embed` so all targets (desktop and WASM) ship as self-contained binaries with no external data path issues.
- **Touch controls:** Virtual on-screen controller (thumbstick on the left for movement and a cast button on the right, leaving room for additional spell buttons in `v4`).
- **Cast input lifecycle:** Design input handling across keyboard, gamepad, and touch so cast buttons can distinguish press/hold/release (or tap-to-confirm), keeping the door open for aimed/channeled spells in `v4` without reworking `v2` input code.
- **Analog movement:** Support normalized analog direction vectors (non-cardinal movement) for both touch thumbstick and gamepad left stick.
- **Web splash screen:** Gate game/audio startup behind an "Enter" button on a splash screen on web to satisfy browser audio autoplay policies.
- **Viewport:** Use a fixed logical resolution / aspect ratio so larger monitors don't gain a vision advantage over smaller screens.
- **Exit behavior on web:** Disable `Escape` quitting on WASM so the browser tab doesn't halt.

## Tasks

- **Input**
  - [x] Support Gamepad input (left stick with deadzone + normalized analog `MovementIntent`, D-pad optional, standard button for cast)
  - [ ] Support Touch input (virtual thumbstick on left, cast button on right, normalized analog `MovementIntent`, multi-touch tracking)
  - [x] Handle input source priority cleanly when keyboard and gamepad are both available
- **Asset Packaging**
  - [ ] Embed `magewars.data` with `//go:embed` and update `cmd/magewars/main.go` to load from the embedded FS
- **WASM / Web Support**
  - [ ] Add web splash screen with an "Enter" button to unlock audio context before starting BGM/gameplay
  - [ ] Switch `Layout` / rendering to a fixed logical resolution / aspect ratio and remove the `WindowSize` vs `screen.Bounds()` mismatch panic
  - [ ] Disable `Escape`-to-quit on WASM (`js/wasm`)
- **Build Scripts (`build.sh`)**
  - [ ] WASM build output (`magewars.wasm`, `wasm_exec.js`, `index.html`)
  - [ ] Windows build (`GOOS=windows GOARCH=amd64`, `-ldflags="-H=windowsgui"`)
  - [ ] macOS build (`GOOS=darwin` for `arm64` / `amd64`)
  - [ ] Linux build (`GOOS=linux GOARCH=amd64`)
