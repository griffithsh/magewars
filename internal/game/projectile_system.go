package game

import (
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
)

// ProjectileSystem listens for CollisionEvents and destroys projectiles that
// impact solid entities, while ignoring collisions between a projectile and its owner.
type ProjectileSystem struct {
	bus       *event.Bus
	events    []*CollisionEvent
	maxEvents int
}

// NewProjectileSystem constructs a new ProjectileSystem.
func NewProjectileSystem(bus *event.Bus) *ProjectileSystem {
	const maxEvents = 1000
	sys := ProjectileSystem{
		bus:       bus,
		events:    make([]*CollisionEvent, 0, maxEvents/10),
		maxEvents: maxEvents,
	}
	event.Subscribe(bus, func(evt *CollisionEvent) {
		if len(sys.events) >= sys.maxEvents {
			return
		}
		sys.events = append(sys.events, evt)
	})
	return &sys
}

// Update processes pending collision events and destroys projectiles on impact,
// and destroys any character entities struck under one-hit-kill rules.
func (s *ProjectileSystem) Update(w *ecs.World, t time.Duration) error {
	for _, evt := range s.events {
		if projA := ecs.Get[Projectile](w, evt.A); projA != nil {
			if evt.B != projA.Owner {
				if cs := ecs.Get[CharacterState](w, evt.B); cs != nil {
					w.DestroyEntity(evt.B)
				}
				w.DestroyEntity(evt.A)
			}
		}

		if projB := ecs.Get[Projectile](w, evt.B); projB != nil {
			if evt.A != projB.Owner {
				if cs := ecs.Get[CharacterState](w, evt.A); cs != nil {
					w.DestroyEntity(evt.A)
				}
				w.DestroyEntity(evt.B)
			}
		}
	}

	s.events = s.events[:0]
	return nil
}
