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
	cam.Follow(w, target, false)

	cam.Update(w, 16*time.Millisecond)

	if cam.X != 200 || cam.Y != 250 {
		t.Fatalf("expected camera clamped to (200, 250), got (%f, %f)", cam.X, cam.Y)
	}
}
