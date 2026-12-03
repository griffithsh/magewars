package game

import (
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
)

// CharacterKilledEvent is published when a character entity is killed by a
// projectile.
type CharacterKilledEvent struct {
	Entity ecs.Entity
	Killer ecs.Entity
}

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
		s.resolveHit(w, evt.A, evt.B)
		s.resolveHit(w, evt.B, evt.A)
	}

	s.events = s.events[:0]
	return nil
}

func (s *ProjectileSystem) resolveHit(w *ecs.World, projEntity, targetEntity ecs.Entity) {
	proj := ecs.Get[Projectile](w, projEntity)
	if proj == nil || targetEntity == proj.Owner {
		return
	}
	if cs := ecs.Get[CharacterState](w, targetEntity); cs != nil && w.Exists(targetEntity) {
		w.DestroyEntity(targetEntity)
		event.Publish(s.bus, &CharacterKilledEvent{
			Entity: targetEntity,
			Killer: proj.Owner,
		})
	}
	w.DestroyEntity(projEntity)
}
