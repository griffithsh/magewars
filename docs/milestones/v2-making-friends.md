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
- **Asset packaging:** Load `./magewars.data` from disk on desktop (`!js`), and embed `magewars.data` via `//go:embed` only for `js/wasm` builds (copied temporarily by `build.sh`, never committed to this repo).
- **Touch controls:** Virtual on-screen controller (floating-origin thumbstick and facing-lock button above it on the left, cast button on the right, leaving room for additional spell buttons in `v4`). Hidden until touch input is detected (and hidden again if keyboard/gamepad input is used).
- **Cast input lifecycle:** `ControllerState` is permanently a stateless, instantaneous snapshot (no press/hold/release history). In `v2`, `Cast` and `CastIntent.Active` remain `bool`; any edge detection (`JustPressed`/`JustReleased` for aimed/channeled spells in `v4`) will live downstream in the gameplay/ECS layer (`CastSystem`).
- **Gamepad cast buttons:** Standardize on the 4 face buttons (`StandardGamepadButtonRightBottom`, `RightRight`, `RightLeft`, `RightTop`, with `GamepadButton0`–`3` fallback). In `v2`, pressing any of the 4 triggers fireball; in `v4`, they map to the 4 distinct spells.
- **Analog movement:** Support normalized analog direction vectors (non-cardinal movement) for both touch thumbstick and gamepad left stick.
- **Web splash screen:** Gate game/audio startup behind a splash screen on `js/wasm` (unlocked by keyboard, gamepad, or touch tap) to satisfy browser audio autoplay policies.
- **Viewport & fair zoom:** Fill the full screen/canvas on every device (no letterboxing) and multiply the camera's dynamic zoom by an equal-area viewport scale (`sqrt((ScreenWidth * ScreenHeight) / (refW * refH))`) so all screen sizes see the same world area while preserving the dramatic near/far zoom.
- **Exit behavior on web:** Disable `Escape` quitting on WASM so the browser tab doesn't halt.
- **Keyboard bindings:** Keep Arrow keys + `Space` (+ `Shift` for facing lock) hardcoded in `keyboardControllerState()` (no `WASD` alternate bindings or `KeyBindings` remapping struct until a later milestone).
- **Facing lock (strafe/backpedal):** Holding the lock button freezes `CharacterState.Facing` in its current direction (pure facing lock, no auto-facing target lock-on), reusing existing `run_<facing>` animations. Mapped to `L1`/`L2`/`R1`/`R2` on gamepad, `Shift` on keyboard, and a virtual lock button on the left side above the thumbstick on touch.

## Tasks

- **Input (Gamepad, Keyboard & Facing Lock)**
  - [x] Support Gamepad input (left stick with deadzone + normalized analog `MovementIntent`, D-pad optional, standard button for cast)
  - [x] Handle input source priority cleanly when keyboard and gamepad are both available
  - [x] Decide cast input lifecycle representation (stateless `ControllerState` / `CastIntent` `bool` in `v2`; edge detection in `CastSystem` for `v4`) and gamepad cast button mapping (any of the 4 face buttons)
  - [x] Decide touch controller stick behavior (floating origin) and visibility (show only after touch detected)
  - [x] Decide whether to support alternate keyboard bindings (keep Arrow keys + `Space` only; defer key remapping to a later milestone)
  - [ ] Update gamepad cast mapping to accept any of the 4 face buttons (`RightBottom`, `RightRight`, `RightLeft`, `RightTop`, with `GamepadButton0`–`3` fallback)
  - [ ] Support facing lock (`LockFacing` on `ControllerState` / `MovementIntent`, skip `Facing` update in `CharacterStateSystem` when held; `L1`/`L2`/`R1`/`R2` on gamepad, `Shift` on keyboard)
  - [ ] Playtest and decide analog stick speed scaling (proportional `0..1` vs. snap to `1.0` past deadzone) and `stickDeadzone` tuning
- **Viewport & Camera Scaling**
  - [ ] Remove the `ebiten.WindowSize()` vs `screen.Bounds()` mismatch panic in `cmd/magewars/magewars.go` and update `camera.ScreenWidth` / `camera.ScreenHeight` from `screen.Bounds()` (or `Layout`) instead of `ebiten.WindowSize()`
  - [ ] Add equal-area viewport scaling (`sqrt((ScreenWidth * ScreenHeight) / (refW * refH))`) to `Camera` in `internal/graphics/camera.go` so `MinZoom`..`MaxZoom` preserves the same visible world area and dramatic opponent-proximity zoom across all screen sizes
- **Touch Input**
  - [ ] Support Touch input (floating-origin thumbstick + facing-lock button above it on the left, cast button on the right, normalized analog `MovementIntent`, multi-touch tracking, show-on-touch visibility, and priority alongside keyboard/gamepad)
- **Asset Packaging (`js/wasm` only)**
  - [ ] Extract `magewars.data` opening in `cmd/magewars/main.go` into a build-tagged helper (`data_desktop.go` with `//go:build !js` using `os.Open("./magewars.data")`, and `data_wasm.go` with `//go:build js && wasm` using `//go:embed magewars.data`)
  - [ ] Add the temporary embedded `magewars.data` path to `.gitignore` so it is never committed
- **WASM / Web Support**
  - [ ] Disable `Escape`-to-quit in `cmd/magewars/magewars.go` when `runtime.GOOS == "js"` (or via `//go:build` constant)
  - [ ] Add a `js/wasm` splash screen state before starting gameplay and calling `bgmPlayer.Play()`, unlocked by keyboard (`Enter`/`Space`), gamepad button, or touch tap
- **Build Scripts (`build.sh`)**
  - [ ] Copy `magewars.data` (resolving symlink with `cp -L`) into the `cmd/magewars/` embed location before building WASM, and remove it afterwards (e.g. via `trap`)
  - [ ] Build `dist/magewars.wasm` (`GOOS=js GOARCH=wasm go build -o ./dist/magewars.wasm ./cmd/magewars`)
  - [ ] Copy `$(go env GOROOT)/lib/wasm/wasm_exec.js` into `dist/`
  - [ ] Add a minimal `index.html` host page (full-viewport canvas, loads `wasm_exec.js` and `magewars.wasm`) and copy it into `dist/`
  - [ ] Windows build (`GOOS=windows GOARCH=amd64`, `-ldflags="-H=windowsgui"`)
  - [ ] macOS build (`GOOS=darwin` for `arm64` / `amd64`)
  - [ ] Linux build (`GOOS=linux GOARCH=amd64`)
