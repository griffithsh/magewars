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

	// Path holds active pathfinding waypoints.
	Path []Vector2
	// PathTimer tracks cooldown before repathing.
	PathTimer time.Duration
	// LastTargetPos stores target position when path was computed.
	LastTargetPos Vector2
}

// MageAISystem evaluates entities with SimpleMageAI and produces MovementIntent
// and CastIntent components.
type MageAISystem struct {
	NavGrid *NavGrid
}

// NewMageAISystem creates a new MageAISystem.
func NewMageAISystem(nav ...*NavGrid) *MageAISystem {
	var ng *NavGrid
	if len(nav) > 0 {
		ng = nav[0]
	}
	return &MageAISystem{NavGrid: ng}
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
			ai.Path = nil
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

		if s.NavGrid == nil {
			// Backward-compatible direct line pursuit and alignment
			if dist > maxRange {
				moveX = sign(dx)
				moveY = sign(dy)
			} else if dist < minRange {
				moveX = -sign(dx)
				moveY = -sign(dy)
			} else {
				absDx := math.Abs(dx)
				absDy := math.Abs(dy)

				if absDx <= tolerance {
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
			continue
		}

		// NavGrid-aware pathfinding and obstacle avoidance
		ai.PathTimer -= dt

		botVec := Vector2{X: pos.Center.X, Y: pos.Center.Y}
		targetVec := Vector2{X: targetPos.Center.X, Y: targetPos.Center.Y}

		hasClearShot := s.NavGrid.HasLineOfSight(botVec, targetVec, 10.0)

		if dist > maxRange || (dist >= minRange && !hasClearShot) {
			// Need to approach target or reposition to gain line of sight
			targetMoved := math.Hypot(targetVec.X-ai.LastTargetPos.X, targetVec.Y-ai.LastTargetPos.Y) > 48.0
			needRepath := len(ai.Path) == 0 || ai.PathTimer <= 0 || targetMoved

			if needRepath {
				ai.Path = s.NavGrid.FindPath(botVec, targetVec)
				ai.LastTargetPos = targetVec
				ai.PathTimer = 300 * time.Millisecond
			}

			// Advance past reached waypoints
			for len(ai.Path) > 0 {
				wp := ai.Path[0]
				if math.Hypot(wp.X-botVec.X, wp.Y-botVec.Y) < 16.0 {
					ai.Path = ai.Path[1:]
					continue
				}
				break
			}

			// Shortcut to subsequent waypoints if line of sight is clear
			for len(ai.Path) > 1 {
				if s.NavGrid.HasLineOfSight(botVec, ai.Path[1], 16.0) {
					ai.Path = ai.Path[1:]
					continue
				}
				break
			}

			if len(ai.Path) > 0 {
				wp := ai.Path[0]
				wdx := wp.X - botVec.X
				wdy := wp.Y - botVec.Y
				wdist := math.Hypot(wdx, wdy)
				if wdist > 0 {
					moveX = wdx / wdist
					moveY = wdy / wdist
				}
			} else {
				moveX = sign(dx)
				moveY = sign(dy)
			}
		} else if dist < minRange {
			// Too close: retreat
			ai.Path = nil
			moveX = -sign(dx)
			moveY = -sign(dy)

			// If direct retreat is blocked by an obstacle/wall behind the bot, try sliding sideways
			checkPos := Vector2{X: botVec.X + moveX*24.0, Y: botVec.Y + moveY*24.0}
			if !s.NavGrid.HasLineOfSight(botVec, checkPos, 16.0) {
				if math.Abs(dx) < math.Abs(dy) {
					moveX = -sign(dx)
					moveY = 0
				} else {
					moveX = 0
					moveY = -sign(dy)
				}
			}
		} else {
			// Combat range with clear line of sight
			ai.Path = nil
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

				// If sliding along closer axis is blocked by an obstacle, slide along other axis
				slideCheck := Vector2{X: botVec.X + moveX*24.0, Y: botVec.Y + moveY*24.0}
				if !s.NavGrid.HasLineOfSight(botVec, slideCheck, 16.0) {
					if moveX != 0 {
						moveX = 0
						moveY = sign(dy)
					} else {
						moveX = sign(dx)
						moveY = 0
					}
				}
			}
		}

		ecs.Add(w, e, &MovementIntent{X: moveX, Y: moveY})
		ecs.Add(w, e, &CastIntent{Active: castActive})
	}

	return nil
}
