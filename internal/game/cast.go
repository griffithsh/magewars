package game

import (
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
)

// FireballCastEvent is published when an entity casts a fireball.
type FireballCastEvent struct {
	Caster   ecs.Entity
	Fireball ecs.Entity
}

// CastIntent indicates that the entity wants to cast a spell.
type CastIntent struct {
	Active bool
	Aim    Vector2 // Reserved for future 360-degree aiming
}

// CastCooldown tracks an entity's spellcasting cooldown.
type CastCooldown struct {
	Remaining time.Duration
	Duration  time.Duration
}

// CastSystem ticks cooldowns and executes spellcasting for entities with an active CastIntent.
type CastSystem struct {
	bus *event.Bus
}

// NewCastSystem creates a new CastSystem.
func NewCastSystem(bus *event.Bus) *CastSystem {
	return &CastSystem{bus: bus}
}

// Update decrements CastCooldown and spawns spells when CastIntent is active and cooldown is ready.
func (s *CastSystem) Update(w *ecs.World, dt time.Duration) error {
	entities := w.Query(ecs.Ty[CastCooldown]())

	for _, e := range entities {
		cd := ecs.Get[CastCooldown](w, e)
		if cd.Remaining > 0 {
			cd.Remaining -= dt
			if cd.Remaining < 0 {
				cd.Remaining = 0
			}
		}

		intent := ecs.Get[CastIntent](w, e)
		if intent != nil && intent.Active && cd.Remaining <= 0 {
			if fb, err := SpawnFireball(w, e); err == nil {
				cd.Remaining = cd.Duration
				if s.bus != nil {
					event.Publish(s.bus, &FireballCastEvent{
						Caster:   e,
						Fireball: fb,
					})
				}
			}
		}
	}

	return nil
}
