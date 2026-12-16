package game

import (
	"fmt"
	"time"

	"github.com/griffithsh/magewars/ecs"
)

// CharacterStateSystem evaluates an entity's MovementIntent and Velocity to update
// its CharacterState (Facing and State), and ensures the entity has the correct
// AnimationCommand applied.
type CharacterStateSystem struct {
	provider AnimationProvider
}

// NewCharacterStateSystem creates a new CharacterStateSystem.
func NewCharacterStateSystem(provider AnimationProvider) *CharacterStateSystem {
	return &CharacterStateSystem{provider: provider}
}

// Update evaluates entities with a CharacterState component.
func (s *CharacterStateSystem) Update(w *ecs.World, t time.Duration) error {
	entities := w.Query(ecs.Ty[CharacterState]())

	const deadStop = 5.0

	for _, e := range entities {
		cs := ecs.Get[CharacterState](w, e)
		mi := ecs.Get[MovementIntent](w, e)
		v := ecs.Get[Velocity](w, e)
		ac := ecs.Get[AnimationCommand](w, e)

		speedSq := 0.0
		if v != nil {
			speedSq = v.LengthSquared()
		}

		hasIntent := mi != nil && (mi.X != 0 || mi.Y != 0)

		if hasIntent {
			if !mi.LockFacing {
				cs.Facing = DirectionFromVector(mi.X, mi.Y, cs.Facing)
			}

			// If moving in opposite direction to existing high velocity, entity is skidding
			if v != nil && speedSq > deadStop && (v.X*mi.X+v.Y*mi.Y) < 0 {
				cs.State = StateSkidding
			} else {
				cs.State = StateRunning
			}
		} else {
			// Intent released: skid while speed is above deadStop, otherwise idle
			if speedSq > deadStop {
				cs.State = StateSkidding
			} else {
				cs.State = StateIdle
			}
		}

		targetTag := fmt.Sprintf("%s.%s_%s", cs.BaseAnimation, cs.State.String(), cs.Facing.String())

		// Fallback for skidding: if skid animation is not in the archive, fall back to idle
		if cs.State == StateSkidding && s.provider != nil {
			if _, ok := s.provider.GetAnimation(targetTag); !ok {
				targetTag = fmt.Sprintf("%s.idle_%s", cs.BaseAnimation, cs.Facing.String())
			}
		}

		// Only apply AnimationCommand when the target animation changes or is missing
		if ac == nil || ac.AnimationName != targetTag {
			ecs.Add(w, e, &AnimationCommand{
				AnimationName: targetTag,
				OnEnd:         AnimationLoops,
				Start:         Beginning,
			})
		}
	}

	return nil
}
