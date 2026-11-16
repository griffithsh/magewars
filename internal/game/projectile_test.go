package game

import (
	"testing"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
)

func TestProjectileSystemCollisionHandling(t *testing.T) {
	w := ecs.NewWorld()
	bus := event.NewBus()
	projSys := NewProjectileSystem(bus)

	caster := w.CreateEntity()
	fb := w.CreateEntity()
	ecs.Add(w, fb, &Projectile{Owner: caster})

	wall := w.CreateEntity()

	// 1. Collision between fireball and owner should be ignored
	event.Publish(bus, &CollisionEvent{
		A:           fb,
		B:           caster,
		Normal:      Vector2{X: 1, Y: 0},
		Penetration: 5.0,
	})

	if err := projSys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !w.Exists(fb) {
		t.Errorf("expected fireball to survive collision with its owner")
	}

	// 2. Collision between fireball and wall should destroy fireball
	event.Publish(bus, &CollisionEvent{
		A:           fb,
		B:           wall,
		Normal:      Vector2{X: 1, Y: 0},
		Penetration: 5.0,
	})

	if err := projSys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if w.Exists(fb) {
		t.Errorf("expected fireball to be destroyed upon colliding with wall")
	}
}

func TestCollisionReversionSystemIgnoresProjectiles(t *testing.T) {
	w := ecs.NewWorld()
	bus := event.NewBus()
	revSys := NewCollisionReversionSystem(bus)

	caster := w.CreateEntity()
	ecs.Add(w, caster, &Position{Center: Center{X: 100, Y: 100}})
	ecs.Add(w, caster, &Mass{Value: 1.0})
	ecs.Add(w, caster, &Velocity{X: 0, Y: 0})

	fb := w.CreateEntity()
	ecs.Add(w, fb, &Position{Center: Center{X: 105, Y: 100}})
	ecs.Add(w, fb, &Projectile{Owner: caster})
	ecs.Add(w, fb, &Mass{Value: 1.0})
	ecs.Add(w, fb, &Velocity{X: 300, Y: 0})

	event.Publish(bus, &CollisionEvent{
		A:           caster,
		B:           fb,
		Normal:      Vector2{X: -1, Y: 0},
		Penetration: 5.0,
	})

	if err := revSys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	casterPos := ecs.Get[Position](w, caster)
	if casterPos.Center.X != 100 || casterPos.Center.Y != 100 {
		t.Errorf("expected caster position unchanged at (100, 100), got (%v, %v)",
			casterPos.Center.X, casterPos.Center.Y)
	}
}
