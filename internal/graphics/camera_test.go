package graphics

import (
	"math"
	"testing"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
)

func TestCamera_InstantFollow(t *testing.T) {
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 100, Y: 200},
	})

	cam := NewCamera()
	cam.FollowSpeed = 0
	cam.Offset = game.Vector2{X: 10, Y: -20}
	cam.Follow(w, target, false)

	cam.Update(w, 16*time.Millisecond)

	expectedX := 110.0
	expectedY := 180.0
	if math.Abs(cam.X-expectedX) > 1e-6 || math.Abs(cam.Y-expectedY) > 1e-6 {
		t.Fatalf("expected camera at (%f, %f), got (%f, %f)", expectedX, expectedY, cam.X, cam.Y)
	}
}

func TestCamera_FollowSnap(t *testing.T) {
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 150, Y: 250},
	})

	cam := NewCamera()
	cam.Follow(w, target, true) // snap = true

	if cam.X != 150 || cam.Y != 250 {
		t.Fatalf("expected camera to immediately snap to (150, 250), got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_SmoothFollow(t *testing.T) {
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 100, Y: 100},
	})

	cam := NewCamera()
	cam.FollowSpeed = 10.0
	cam.Follow(w, target, false)

	cam.Update(w, 16*time.Millisecond)

	if cam.X <= 0 || cam.X >= 100 {
		t.Fatalf("expected camera X to be smoothly interpolated between 0 and 100, got %f", cam.X)
	}

	for i := 0; i < 100; i++ {
		cam.Update(w, 16*time.Millisecond)
	}

	if math.Abs(cam.X-100) > 0.1 || math.Abs(cam.Y-100) > 0.1 {
		t.Fatalf("expected camera to converge close to 100, got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_MissingTarget(t *testing.T) {
	w := ecs.NewWorld()
	cam := NewCamera()
	cam.SnapTo(42, 84)
	cam.Target = 999999

	cam.Update(w, 16*time.Millisecond)

	if cam.X != 42 || cam.Y != 84 {
		t.Fatalf("expected position to remain unchanged, got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_Bounds(t *testing.T) {
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 500, Y: 500},
	})

	cam := NewCamera()
	cam.FollowSpeed = 0
	cam.Bounds = CameraBounds{
		MinX:    -100,
		MaxX:    200,
		MinY:    -100,
		MaxY:    250,
		Enabled: true,
	}
	// Without viewport info, clampToBounds falls back to raw bounds.
	cam.Follow(w, target, false)

	cam.Update(w, 16*time.Millisecond)

	if cam.X != 200 || cam.Y != 250 {
		t.Fatalf("expected camera clamped to (200, 250), got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_BoundsWithViewport(t *testing.T) {
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 500, Y: 500},
	})

	cam := NewCamera()
	cam.FollowSpeed = 0
	cam.DynamicZoom = false
	cam.Zoom = 2.0
	cam.ScreenWidth = 400
	cam.ScreenHeight = 300
	// Viewport in world units: 400/2=200 wide, 300/2=150 tall.
	// Half viewport: 100 wide, 75 tall.
	// Level bounds: 0..600 x 0..400
	// Effective focus range X: 100..500, Y: 75..325
	cam.Bounds = CameraBounds{
		MinX:    0,
		MaxX:    600,
		MinY:    0,
		MaxY:    400,
		Enabled: true,
	}
	cam.Follow(w, target, false)
	cam.Update(w, 16*time.Millisecond)

	if cam.X != 500 || cam.Y != 325 {
		t.Fatalf("expected camera clamped to (500, 325), got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_BoundsSmallLevel(t *testing.T) {
	// When the level is smaller than the viewport, the camera should center
	// on the level.
	w := ecs.NewWorld()
	target := w.CreateEntity()
	ecs.Add(w, target, &game.Position{
		Center: game.Center{X: 0, Y: 0},
	})

	cam := NewCamera()
	cam.FollowSpeed = 0
	cam.DynamicZoom = false
	cam.Zoom = 1.0
	cam.ScreenWidth = 800
	cam.ScreenHeight = 600
	// Level is only 200x100 — smaller than the 800x600 viewport.
	cam.Bounds = CameraBounds{
		MinX:    0,
		MaxX:    200,
		MinY:    0,
		MaxY:    100,
		Enabled: true,
	}
	cam.Follow(w, target, false)
	cam.Update(w, 16*time.Millisecond)

	// Camera should center on the level: (100, 50).
	if cam.X != 100 || cam.Y != 50 {
		t.Fatalf("expected camera centered at (100, 50), got (%f, %f)", cam.X, cam.Y)
	}
}

func TestCamera_DynamicZoom_StartsAtOneAndScalesWithDistance(t *testing.T) {
	w := ecs.NewWorld()
	player := w.CreateEntity()
	ecs.Add(w, player, &game.Position{Center: game.Center{X: 0, Y: 0}})
	ecs.Add(w, player, &game.CharacterState{BaseAnimation: "mage"})

	cam := NewCamera()
	if cam.Zoom != 1.0 {
		t.Fatalf("expected initial zoom 1.0, got %f", cam.Zoom)
	}
	cam.ZoomSpeed = 0 // instant snap for deterministic distance-curve checks
	cam.Follow(w, player, true)

	// No opponents: stays at 1.0x.
	cam.Update(w, 16*time.Millisecond)
	if cam.Zoom != 1.0 {
		t.Fatalf("expected zoom 1.0 with no opponents, got %f", cam.Zoom)
	}

	// Non-mage entity nearby should be ignored.
	prop := w.CreateEntity()
	ecs.Add(w, prop, &game.Position{Center: game.Center{X: 10, Y: 0}})
	cam.Update(w, 16*time.Millisecond)
	if cam.Zoom != 1.0 {
		t.Fatalf("expected zoom 1.0 when only non-mage entity is near, got %f", cam.Zoom)
	}

	// Opponent beyond ZoomFarDistance: stays at 1.0x.
	opponent := w.CreateEntity()
	oppPos := &game.Position{Center: game.Center{X: cam.ZoomFarDistance + 100, Y: 0}}
	ecs.Add(w, opponent, oppPos)
	ecs.Add(w, opponent, &game.CharacterState{BaseAnimation: "mage"})

	cam.Update(w, 16*time.Millisecond)
	if cam.Zoom != 1.0 {
		t.Fatalf("expected zoom 1.0 when opponent is far, got %f", cam.Zoom)
	}

	// Opponent moves progressively closer: zoom should monotonically increase.
	prevZoom := cam.Zoom
	for _, dist := range []float64{400, 290, 150} {
		oppPos.Center.X = dist
		cam.Update(w, 16*time.Millisecond)
		if cam.Zoom <= prevZoom || cam.Zoom >= cam.MaxZoom {
			t.Fatalf("expected zoom to increase smoothly between %f and %f at dist %f, got %f", prevZoom, cam.MaxZoom, dist, cam.Zoom)
		}
		prevZoom = cam.Zoom
	}

	// Opponent at or within ZoomNearDistance: reaches 3.0x.
	oppPos.Center.X = cam.ZoomNearDistance
	cam.Update(w, 16*time.Millisecond)
	if math.Abs(cam.Zoom-3.0) > 1e-6 {
		t.Fatalf("expected zoom 3.0 when opponent is at near distance, got %f", cam.Zoom)
	}
}

func TestCamera_DynamicZoom_SmoothTransition(t *testing.T) {
	w := ecs.NewWorld()
	player := w.CreateEntity()
	ecs.Add(w, player, &game.Position{Center: game.Center{X: 0, Y: 0}})
	ecs.Add(w, player, &game.CharacterState{BaseAnimation: "mage"})

	opponent := w.CreateEntity()
	ecs.Add(w, opponent, &game.Position{Center: game.Center{X: 10, Y: 0}})
	ecs.Add(w, opponent, &game.CharacterState{BaseAnimation: "mage"})

	cam := NewCamera()
	cam.Follow(w, player, true)

	// First frame should interpolate partially towards 3.0, not snap immediately.
	cam.Update(w, 16*time.Millisecond)
	if cam.Zoom <= 1.0 || cam.Zoom >= 3.0 {
		t.Fatalf("expected zoom to smoothly interpolate between 1.0 and 3.0, got %f", cam.Zoom)
	}

	// After enough frames, zoom should converge close to 3.0.
	for i := 0; i < 200; i++ {
		cam.Update(w, 16*time.Millisecond)
	}
	if math.Abs(cam.Zoom-3.0) > 0.01 {
		t.Fatalf("expected zoom to converge close to 3.0, got %f", cam.Zoom)
	}
}

func TestCamera_DynamicZoom_MultipleOpponents(t *testing.T) {
	w := ecs.NewWorld()
	player := w.CreateEntity()
	ecs.Add(w, player, &game.Position{Center: game.Center{X: 0, Y: 0}})
	ecs.Add(w, player, &game.CharacterState{BaseAnimation: "mage"})

	farOpp := w.CreateEntity()
	ecs.Add(w, farOpp, &game.Position{Center: game.Center{X: 1000, Y: 0}})
	ecs.Add(w, farOpp, &game.CharacterState{BaseAnimation: "mage"})

	closeOpp := w.CreateEntity()
	closePos := &game.Position{Center: game.Center{X: 50, Y: 0}}
	ecs.Add(w, closeOpp, closePos)
	ecs.Add(w, closeOpp, &game.CharacterState{BaseAnimation: "mage"})

	cam := NewCamera()
	cam.ZoomSpeed = 0
	cam.Follow(w, player, true)

	// Closest opponent is within ZoomNearDistance -> should zoom to 3.0x despite farOpp.
	cam.Update(w, 16*time.Millisecond)
	if math.Abs(cam.Zoom-3.0) > 1e-6 {
		t.Fatalf("expected zoom 3.0 driven by closest opponent, got %f", cam.Zoom)
	}

	// Move the close opponent far away as well -> should return to 1.0x.
	closePos.Center.X = 1000
	cam.Update(w, 16*time.Millisecond)
	if math.Abs(cam.Zoom-1.0) > 1e-6 {
		t.Fatalf("expected zoom 1.0 when all opponents are far, got %f", cam.Zoom)
	}
}
