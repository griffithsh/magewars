package game_test

import (
	"testing"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
)

func TestMageAISystem_ApproachWhenFar(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{Center: game.Center{X: 500, Y: 500}})

	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 0, Y: 0}})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:   target,
		MinRange: 90,
		MaxRange: 240,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || mi.X != 1.0 || mi.Y != 1.0 {
		t.Fatalf("expected intent (1.0, 1.0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || ci.Active {
		t.Fatalf("expected cast intent inactive, got %+v", ci)
	}
}

func TestMageAISystem_RetreatWhenTooClose(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{Center: game.Center{X: 100, Y: 100}})

	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 130, Y: 130}})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:   target,
		MinRange: 90,
		MaxRange: 240,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	// target is at -30, -30 relative to AI, so retreat should move +1.0, +1.0 away from target
	if mi == nil || mi.X != 1.0 || mi.Y != 1.0 {
		t.Fatalf("expected retreat intent (1.0, 1.0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || ci.Active {
		t.Fatalf("expected cast intent inactive, got %+v", ci)
	}
}

func TestMageAISystem_SlideToAlign(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{Center: game.Center{X: 150, Y: 250}})

	// AI at (100, 100). dx = 50, dy = 150. Distance ~ 158 (combat range 90..240).
	// Closer on X (|dx|=50 < |dy|=150), so slide on X towards target.
	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:         target,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || mi.X != 1.0 || mi.Y != 0.0 {
		t.Fatalf("expected slide intent (1.0, 0.0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || ci.Active {
		t.Fatalf("expected cast intent inactive, got %+v", ci)
	}
}

func TestMageAISystem_AlignedVerticalFires(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{Center: game.Center{X: 105, Y: 250}})

	// AI at (100, 100). dx = 5, dy = 150. |dx| = 5 <= tolerance (20).
	// Vertically aligned, dy > 0 -> should face South and CastIntent{Active: true}, MovementIntent{0, 0}.
	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, ai, &game.CharacterState{Facing: game.DirectionNorth})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:         target,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || mi.X != 0.0 || mi.Y != 0.0 {
		t.Fatalf("expected stop intent (0, 0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || !ci.Active {
		t.Fatalf("expected cast intent active, got %+v", ci)
	}
	cs := ecs.Get[game.CharacterState](w, ai)
	if cs == nil || cs.Facing != game.DirectionSouth {
		t.Fatalf("expected facing South, got %v", cs)
	}
}

func TestMageAISystem_AlignedHorizontalFires(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{Center: game.Center{X: 250, Y: 105}})

	// AI at (100, 100). dx = 150, dy = 5. |dy| = 5 <= tolerance (20).
	// Horizontally aligned, dx > 0 -> should face East and CastIntent{Active: true}, MovementIntent{0, 0}.
	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, ai, &game.CharacterState{Facing: game.DirectionNorth})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:         target,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || mi.X != 0.0 || mi.Y != 0.0 {
		t.Fatalf("expected stop intent (0, 0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || !ci.Active {
		t.Fatalf("expected cast intent active, got %+v", ci)
	}
	cs := ecs.Get[game.CharacterState](w, ai)
	if cs == nil || cs.Facing != game.DirectionEast {
		t.Fatalf("expected facing East, got %v", cs)
	}
}

func TestMageAISystem_TargetDestroyedIdles(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewMageAISystem()

	ai := w.CreateEntity()
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:   999999, // non-existent target
		MinRange: 90,
		MaxRange: 240,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || mi.X != 0 || mi.Y != 0 {
		t.Fatalf("expected idle intent (0, 0), got %+v", mi)
	}
	ci := ecs.Get[game.CastIntent](w, ai)
	if ci == nil || ci.Active {
		t.Fatalf("expected cast intent inactive, got %+v", ci)
	}
}

func TestMageAISystem_NavGrid_NavigatesAroundObstacle(t *testing.T) {
	// 5x5 grid with 64x64 tiles
	grid := game.NewCustomNavGrid(5, 5, 64, 64)
	// Block middle column from y=1 to y=3
	grid.SetSolid(2, 1, true)
	grid.SetSolid(2, 2, true)
	grid.SetSolid(2, 3, true)

	w := ecs.NewWorld()
	sys := game.NewMageAISystem(grid)

	// Target at (3, 2)
	target := w.CreateEntity()
	targetPos := grid.TileToWorld(3, 2)
	ecs.Add(w, target, &game.Position{Center: game.Center{X: targetPos.X, Y: targetPos.Y}})

	// AI at (1, 2). Distance is 128px (within combat range 90..240, horizontally aligned).
	// Without NavGrid, it would stand still and shoot fireballs into the wall.
	// With NavGrid, line of sight is blocked by the wall at (2, 2), so it must NOT shoot,
	// and must move around the wall instead.
	ai := w.CreateEntity()
	aiPos := grid.TileToWorld(1, 2)
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: aiPos.X, Y: aiPos.Y}})
	ecs.Add(w, ai, &game.CharacterState{Facing: game.DirectionEast})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:         target,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ci := ecs.Get[game.CastIntent](w, ai)
	if ci != nil && ci.Active {
		t.Fatalf("expected cast intent inactive because wall blocks line of sight, got active")
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || (mi.X == 0 && mi.Y == 0) {
		t.Fatalf("expected bot to move to navigate around obstacle, got zero movement intent: %+v", mi)
	}
	// Direct move into wall would be mi.X > 0 and mi.Y == 0.
	// Path around wall must move vertically (Y != 0) towards y=0 or y=4.
	if mi.Y == 0 {
		t.Fatalf("expected bot to steer vertically around the wall (Y != 0), got mi: %+v", mi)
	}
}

func TestMageAISystem_NavGrid_SteersAroundObstacleWhenFar(t *testing.T) {
	grid := game.NewCustomNavGrid(5, 5, 64, 64)
	// Block wall at (2, 2) and (2, 3)
	grid.SetSolid(2, 2, true)
	grid.SetSolid(2, 3, true)

	w := ecs.NewWorld()
	sys := game.NewMageAISystem(grid)

	target := w.CreateEntity()
	targetPos := grid.TileToWorld(4, 2)
	ecs.Add(w, target, &game.Position{Center: game.Center{X: targetPos.X, Y: targetPos.Y}})

	ai := w.CreateEntity()
	aiPos := grid.TileToWorld(1, 2)
	ecs.Add(w, ai, &game.Position{Center: game.Center{X: aiPos.X, Y: aiPos.Y}})
	ecs.Add(w, ai, &game.SimpleMageAI{
		Target:   target,
		MinRange: 90,
		MaxRange: 150, // Far away: dist ~ 192 > maxRange
	})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mi := ecs.Get[game.MovementIntent](w, ai)
	if mi == nil || (mi.X == 0 && mi.Y == 0) {
		t.Fatalf("expected non-zero movement intent, got %+v", mi)
	}
	// Direct move without pathfinding is (1.0, 0.0), walking straight into the obstacle at (2, 2).
	// With NavGrid, waypoint directs around obstacle (Y < 0 towards row 1 or row 0).
	if mi.Y >= 0 {
		t.Fatalf("expected bot to steer northward around the obstacle (mi.Y < 0), got %+v", mi)
	}
}

