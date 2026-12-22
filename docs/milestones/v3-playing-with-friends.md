# Playing with Friends

Status: Not started

## Description

This release is all about allowing people to play together over a network. A dedicated authoritative server hosts a single arena lobby, and both desktop and `js/wasm` clients can connect to it to play together.

## Out of Scope

- Start screen, main menu, or multi-lobby browser
- In-game server configuration or text-entry UI (server address is passed via `-server` CLI flag on desktop or `?server=` query param on WASM; omitting it launches offline single-player against AI)
- Custom player name entry UI (names are auto-assigned by the server, with an optional `-name` / `?name=` override)
- Multiple concurrent matches/rooms per server (one lobby per server instance)
- Raw TCP/UDP transport (WebSockets only)
- Client-side prediction / rollback (authoritative server snapshots only for `v3`)

## Decisions

- **Unified client/server architecture (local-server singleplayer):** Extract the authoritative simulation (`ecs.World`, systems, spawning, and match/lobby state) into a transport-agnostic `GameServer` with `Step(dt)`. The client (`cmd/magewars`) always renders from `Snapshot` and `Event` messages into a local render-only `ecs.World`.
  - **Singleplayer:** Runs `GameServer` in-process using direct Go struct passing (no serialization) and synchronous `Step(dt)` inside Ebiten's `Update()`, auto-starting immediately with 1 human + 1 `MageAISystem` opponent (preserving `Ctrl+R` instant reset).
  - **Multiplayer:** `cmd/magewars-server` drives the same `GameServer` on a `16ms` ticker and bridges messages over WebSockets.
- **WebSockets everywhere:** Use WebSockets (e.g., `coder/websocket`, which supports both desktop Go and `js/wasm`) as the sole network transport so desktop and browser clients share one codebase and work behind standard `wss://` TLS proxies (such as Fly.io).
- **Server selection & offline fallback:**
  - Desktop: `-server <ws-or-wss-url>` CLI flag.
  - WASM: `?server=<ws-or-wss-url>` URL query parameter.
  - When no server is specified, the client spins up the in-process `GameServer` in single-player AI mode.
- **Lobby access control:** Support an optional `MAGEWARS_SECRET` env var (or `-secret` flag) checked on WebSocket upgrade (e.g., `?secret=...` in the server URL) so only friends with the invite link can join the lobby, without needing user accounts or a login UI.
- **Server hardening:** Enforce WebSocket `OriginPatterns` (`griffithsh.github.io`, `localhost:*`), a hard cap of 10 concurrent connected clients, strict per-message read size limits, idle timeouts, and server-side input validation/clamping (finite `MoveX`/`MoveY` in `[-1, 1]`).
- **WASM splash & connect timing:** On `js/wasm`, start connecting to the WebSocket immediately on load (so a sleeping Fly.io machine can wake up) while keeping `bgmPlayer.Play()` gated behind the `v2` splash screen tap/keypress.
- **Protocol extensibility:** Keep the client-server protocol open to spell slot/type, target/aim coordinates, and aiming/channeling state so future `v4` spells (such as the sniping skill-shot) don't require a protocol rewrite. Camera pan and crosshair preview remain client-side presentation.
- **Wire messages:**
  - `Welcome` (Server → Client): assigned player ID/entity, level name, tick rate.
  - `Input` (Client → Server): sequence/tick number, `MoveX`, `MoveY`, `LockFacing`, `SpellSlot`, `CastActive`, `AimX`, `AimY`, `Aiming`.
  - `LobbyState` (Server → Client): connected players (ID, auto-assigned name, ping in ms, host/ready status) and match state (`Waiting`, `Playing`, `RoundOver`).
  - `Snapshot` (Server → Client): server tick + dynamic entities (`Position`, `Sprite`, `RenderOffset`, `Scale`, `Tint`, `Alpha`, `Hidden`, `SpriteRepeat`, and `CharacterState` for camera framing). Static level tiles are not re-sent each tick.
  - `Event` (Server → Client): `FireballCast`, `CharacterKilled`, and `MatchReset` so clients trigger local SFX and BGM fadeout.
  - `Ping` / `Pong`: periodic RTT measurement to display each player's latency in the lobby.
- **Single-lobby lifecycle & spectators:**
  - Connecting drops the player straight into the server's lobby overlay (showing connected players, their ping, and a controller-native prompt to start once ≥2 players are present).
  - Active matches are capped at **2 players**; additional connected clients (up to the hard cap of 10 total connections) are placed on a **Spectators** team and watch the match via snapshots.
  - After a `CharacterKilled` event, the server holds a brief `RoundOver` banner (~2–3s) and then returns all connected clients to the lobby overlay.
  - If an active player disconnects mid-round, the server cleans up their entity and returns the match to the lobby if fewer than 2 active players remain.

## Tasks

- **Protocol & Shared Client/Server Core**
  - [ ] Define message types (`Welcome`, `Input`, `LobbyState`, `Snapshot`, `Event`, `Ping`/`Pong`, `StartMatch`) with `v4`-ready cast/aim fields
  - [ ] Define a lightweight transport/session boundary supporting both in-process direct struct passing and WebSocket connections
  - [ ] Extract `GameServer` (`ecs.World`, gameplay systems, `Step(dt)`, spawning, and match/lobby state machine: `Waiting` → `Playing` → `RoundOver` → `Waiting`, plus single-player auto-start with `MageAISystem`)
  - [ ] Refactor `cmd/magewars` to render from `Snapshot` and `Event` messages in a render-only `ecs.World` using a server-to-client entity ID map (reusing local `LoadLevel` for static tiles, `Camera.Follow` for the local player or active fighters when spectating, and local SFX/BGM triggers)
- **WebSocket Transport & Dedicated Server (`cmd/magewars-server`)**
  - [ ] Add WebSocket dial/accept helpers compatible with both desktop and `js/wasm`
  - [ ] Wire `cmd/magewars-server` to load `magewars.data`, run `GameServer` at a fixed `16ms` tick, assign player names/IDs and teams (2 active players max + Spectators up to 10 total connections), track per-client RTT (`Ping`/`Pong`), and handle disconnects
- **Client Networking (`cmd/magewars`)**
  - [ ] Parse `-server` / `?server=` (desktop vs `js/wasm` build-tagged helper) and use the in-process `GameServer` when omitted
  - [ ] Connect to remote server over WebSocket when specified, sending `ControllerState` as `Input` messages and applying incoming `Snapshot`/`Event`/`LobbyState` messages
- **Lobby & Connection Overlays**
  - [ ] Render minimal controller-native `Connecting…` and `Disconnected / Error` overlays (with retry)
  - [ ] Render a minimal controller-native lobby overlay (connected player list with team/spectator status, ping in ms, and Start trigger when ≥2 players are connected)
  - [ ] Render a brief `RoundOver` overlay before returning to the lobby
- **Build & Hosting (Fly.io)**
  - [ ] Add `GET /health` endpoint and `OriginPatterns` + optional `MAGEWARS_SECRET` token check to `cmd/magewars-server`
  - [ ] Add hard cap of 10 connections, WebSocket read-size limit, idle timeout, and `Input` validation/clamping on the server
  - [ ] Add multi-stage `Dockerfile` (non-root user, builds `cmd/magewars-server`, bundles `magewars.data` via `cp -L`)
  - [ ] Add `fly.toml` (`force_https = true`, `auto_stop_machines`, `auto_start_machines`) and deploy script / `build.sh` server target
