package game

import (
	"math"
	"time"

	"github.com/griffithsh/magewars/ecs"
)

// SimpleMageAI controls an opponent mage by pursuing the target, sliding into
// alignment within combat range, and casting fireballs.
type SimpleMageAI struct {
	Target         ecs.Entity
	MinRange       float64
	MaxRange       float64
	AlignTolerance float64
}

// MageAISystem evaluates entities with SimpleMageAI and produces MovementIntent
// and CastIntent components.
type MageAISystem struct{}

// NewMageAISystem creates a new MageAISystem.
func NewMageAISystem() *MageAISystem {
	return &MageAISystem{}
}

func sign(v float64) float64 {
	if v > 0 {
		return 1.0
	}
	if v < 0 {
		return -1.0
	}
	return 0
}

// Update processes AI decisions for all entities with SimpleMageAI.
func (s *MageAISystem) Update(w *ecs.World, dt time.Duration) error {
	entities := w.Query(ecs.Ty[SimpleMageAI](), ecs.Ty[Position]())

	for _, e := range entities {
		ai := ecs.Get[SimpleMageAI](w, e)
		pos := ecs.Get[Position](w, e)

		targetPos := ecs.Get[Position](w, ai.Target)
		if targetPos == nil {
			// Target is dead or missing: idle
			ecs.Add(w, e, &MovementIntent{X: 0, Y: 0})
			ecs.Add(w, e, &CastIntent{Active: false})
			continue
		}

		minRange := ai.MinRange
		if minRange <= 0 {
			minRange = 90.0
		}
		maxRange := ai.MaxRange
		if maxRange <= 0 {
			maxRange = 240.0
		}
		tolerance := ai.AlignTolerance
		if tolerance <= 0 {
			tolerance = 20.0
		}

		dx := targetPos.Center.X - pos.Center.X
		dy := targetPos.Center.Y - pos.Center.Y
		dist := math.Hypot(dx, dy)

		var moveX, moveY float64
		castActive := false

		if dist > maxRange {
			// Far away: approach target
			moveX = sign(dx)
			moveY = sign(dy)
		} else if dist < minRange {
			// Too close: retreat from target
			moveX = -sign(dx)
			moveY = -sign(dy)
		} else {
			// Combat range: check alignment
			absDx := math.Abs(dx)
			absDy := math.Abs(dy)

			if absDx <= tolerance {
				// Vertically aligned: stop and aim North/South
				moveX = 0
				moveY = 0
				castActive = true
				if cs := ecs.Get[CharacterState](w, e); cs != nil {
					if dy > 0 {
						cs.Facing = DirectionSouth
					} else {
						cs.Facing = DirectionNorth
					}
				}
			} else if absDy <= tolerance {
				// Horizontally aligned: stop and aim East/West
				moveX = 0
				moveY = 0
				castActive = true
				if cs := ecs.Get[CharacterState](w, e); cs != nil {
					if dx > 0 {
						cs.Facing = DirectionEast
					} else {
						cs.Facing = DirectionWest
					}
				}
			} else {
				// Not aligned: slide along the closer axis to align
				if absDx < absDy {
					moveX = sign(dx)
					moveY = 0
				} else {
					moveX = 0
					moveY = sign(dy)
				}
			}
		}

		ecs.Add(w, e, &MovementIntent{X: moveX, Y: moveY})
		ecs.Add(w, e, &CastIntent{Active: castActive})
	}

	return nil
}
