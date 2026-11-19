package game

import (
	"time"

	"github.com/griffithsh/magewars/ecs"
)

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
type CastSystem struct{}

// NewCastSystem creates a new CastSystem.
func NewCastSystem() *CastSystem {
	return &CastSystem{}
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
			if _, err := SpawnFireball(w, e); err == nil {
				cd.Remaining = cd.Duration
			}
		}
	}

	return nil
}
