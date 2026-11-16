package game

import (
	"fmt"
	"time"

	"github.com/griffithsh/magewars/ecs"
)

// Projectile marks an entity as a projectile and tracks the caster that created it.
type Projectile struct {
	Owner ecs.Entity
}

// SpawnFireball creates a new fireball projectile entity moving in the direction
// the caster is facing.
func SpawnFireball(w *ecs.World, caster ecs.Entity) (ecs.Entity, error) {
	pos := ecs.Get[Position](w, caster)
	if pos == nil {
		return 0, fmt.Errorf("caster %d has no Position component", caster)
	}

	facing := DirectionSouth
	if cs := ecs.Get[CharacterState](w, caster); cs != nil {
		facing = cs.Facing
	}

	const (
		fireballSpeed  = 400.0
		offsetDistance = 26.0
		fireballRadius = 8.0
		maxLifespan    = 3 * time.Second
	)

	var spawnX, spawnY float64
	var velX, velY float64

	switch facing {
	case DirectionNorth:
		spawnX, spawnY = pos.Center.X, pos.Center.Y-offsetDistance
		velX, velY = 0, -fireballSpeed
	case DirectionSouth:
		spawnX, spawnY = pos.Center.X, pos.Center.Y+offsetDistance
		velX, velY = 0, fireballSpeed
	case DirectionEast:
		spawnX, spawnY = pos.Center.X+offsetDistance, pos.Center.Y
		velX, velY = fireballSpeed, 0
	case DirectionWest:
		spawnX, spawnY = pos.Center.X-offsetDistance, pos.Center.Y
		velX, velY = -fireballSpeed, 0
	}

	fb := w.CreateEntity()

	ecs.Add(w, fb, &Position{
		Center:   Center{X: spawnX, Y: spawnY},
		Layer:    15,
		Absolute: false,
	})
	ecs.Add(w, fb, &Velocity{X: velX, Y: velY, Z: 0})
	ecs.Add(w, fb, &Acceleration{})
	ecs.Add(w, fb, &Force{})
	ecs.Add(w, fb, &Mass{Value: 1.0})
	ecs.Add(w, fb, &CollidableCircle{Radius: fireballRadius})
	ecs.Add(w, fb, &Projectile{Owner: caster})
	ecs.Add(w, fb, &ecs.Expiry{Remaining: maxLifespan})
	ecs.Add(w, fb, &AnimationCommand{
		AnimationName: "fireball.revolve",
		OnEnd:         AnimationLoops,
		Start:         Beginning,
	})

	return fb, nil
}
