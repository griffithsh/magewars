package game_test

import (
	"testing"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
)

func TestCastSystem_SpawnsWhenReady(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewCastSystem()

	caster := w.CreateEntity()
	ecs.Add(w, caster, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, caster, &game.CharacterState{Facing: game.DirectionSouth})
	ecs.Add(w, caster, &game.CastCooldown{
		Remaining: 0,
		Duration:  500 * time.Millisecond,
	})
	ecs.Add(w, caster, &game.CastIntent{Active: true})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cd := ecs.Get[game.CastCooldown](w, caster)
	if cd.Remaining != 500*time.Millisecond {
		t.Errorf("expected cooldown to reset to 500ms, got %v", cd.Remaining)
	}

	projs := w.Query(ecs.Ty[game.Projectile]())
	if len(projs) != 1 {
		t.Fatalf("expected 1 projectile spawned, got %d", len(projs))
	}
	proj := ecs.Get[game.Projectile](w, projs[0])
	if proj.Owner != caster {
		t.Errorf("expected projectile owner %d, got %d", caster, proj.Owner)
	}
}

func TestCastSystem_CooldownBlocksSpawning(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewCastSystem()

	caster := w.CreateEntity()
	ecs.Add(w, caster, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, caster, &game.CharacterState{Facing: game.DirectionSouth})
	ecs.Add(w, caster, &game.CastCooldown{
		Remaining: 300 * time.Millisecond,
		Duration:  500 * time.Millisecond,
	})
	ecs.Add(w, caster, &game.CastIntent{Active: true})

	// Advance 100ms
	if err := sys.Update(w, 100*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cd := ecs.Get[game.CastCooldown](w, caster)
	if cd.Remaining != 200*time.Millisecond {
		t.Errorf("expected cooldown 200ms, got %v", cd.Remaining)
	}

	projs := w.Query(ecs.Ty[game.Projectile]())
	if len(projs) != 0 {
		t.Errorf("expected 0 projectiles, got %d", len(projs))
	}
}

func TestCastSystem_NoSpawnWhenInactive(t *testing.T) {
	w := ecs.NewWorld()
	sys := game.NewCastSystem()

	caster := w.CreateEntity()
	ecs.Add(w, caster, &game.Position{Center: game.Center{X: 100, Y: 100}})
	ecs.Add(w, caster, &game.CharacterState{Facing: game.DirectionSouth})
	ecs.Add(w, caster, &game.CastCooldown{
		Remaining: 0,
		Duration:  500 * time.Millisecond,
	})
	ecs.Add(w, caster, &game.CastIntent{Active: false})

	if err := sys.Update(w, 16*time.Millisecond); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	projs := w.Query(ecs.Ty[game.Projectile]())
	if len(projs) != 0 {
		t.Errorf("expected 0 projectiles, got %d", len(projs))
	}
}
