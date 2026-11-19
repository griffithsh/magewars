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
