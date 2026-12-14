# AGENTS.md

## Project Scope & Stage

Mage Wars is an in development prototype of a 2D arena mage battle game in Go (`ebiten/v2`).
The files in [docs/milestones/](docs/milestones/) contain the feature roadmap separated into _ordered_ milestone releases. All files that describe a version/release/milestone should contain a Status: line describing whether they are complete, in progress, or not started.

**Out of scope for now** (do not add or wire up unless asked):
- UI, menus, or user configuration screens
- Networking / client-server multiplayer (`cmd/magewars-server` and `build.sh` are unused for MVP)
- WASM or multi-target build support
- Extra physics systems like `GroundFrictionSystem`, `FrictionSystem`, or `AirDragSystem`

## Testing Policy

Avoid accumulating tests for prototype gameplay code.
- **Do not add new `*_test.go` files or test cases** for gameplay feel, tuning constants, AI heuristics, camera smoothing/zooming, animation/state wiring, or rendering unless explicitly requested or fixing a subtle logic bug.
- **Keep tests focused on** pure, stable infrastructure and tricky geometry/parsing (`ecs/`, `event/`, `internal/game/collision_system.go`, `internal/game/nav.go`, `internal/data/`).
- Verify gameplay changes by building and running the game rather than writing unit tests that lock down tuning behavior.

## Architecture Notes

- **Custom ECS (`ecs/`):** Uses `ecs.World`, `ecs.Add`, `ecs.Get`, `World.Query`, and `System.Update(w, dt)`. Keep things direct; do not introduce external ECS libraries or extra abstraction layers.
- **Intent decoupling:** Input producers (keyboard input in `cmd/magewars/magewars.go`, CPU logic in `internal/game/ai.go`) write `MovementIntent` and `CastIntent` components; execution systems (`SteeringSystem`, `CastSystem`) consume them. Preserve this separation.
- **Controller-native input:** A controller is the canonical input scheme; keyboard and touch (virtual on-screen controller) emulate it. Do not add mouse/pointing-device input in gameplay or menus (see [docs/README.md](docs/README.md)).
- **System ordering matters:** `MotionSystem` resets `Force` and `Acceleration` after integrating velocity/position, so force-producing systems must run before it. `CollisionSystem` and `CollisionReversionSystem` also depend on update order relative to motion/projectiles.
- **Assets:** `magewars.data` is a symlink to an external directory (`/home/huw/src/magewars-tiled/magewars.data`), and `embedded/` holds embedded assets.

## Common Commands

- Compile check: `go build ./...`
- Run the game: `go run ./cmd/magewars`
- Run existing tests: `go test ./...`

## Code Style

- Prefer small, direct edits over new interfaces, config structs, or premature generalization.
