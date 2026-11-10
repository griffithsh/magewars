package game

import "math"

// Direction represents a cardinal facing direction.
type Direction int

const (
	DirectionSouth Direction = iota
	DirectionNorth
	DirectionEast
	DirectionWest
)

func (d Direction) String() string {
	switch d {
	case DirectionNorth:
		return "north"
	case DirectionEast:
		return "east"
	case DirectionWest:
		return "west"
	default:
		return "south"
	}
}

// DirectionFromVector returns the primary cardinal direction indicated by the
// vector (x, y). When moving diagonally (|x| == |y|), it retains current if
// current is one of the active components; otherwise it defaults to the vertical
// component.
func DirectionFromVector(x, y float64, current Direction) Direction {
	if x == 0 && y == 0 {
		return current
	}

	absX := math.Abs(x)
	absY := math.Abs(y)

	if absX > absY {
		if x > 0 {
			return DirectionEast
		}
		return DirectionWest
	}

	if absY > absX {
		if y > 0 {
			return DirectionSouth
		}
		return DirectionNorth
	}

	// Tie-break for diagonals (|x| == |y|)
	isEast := x > 0
	isSouth := y > 0

	if isEast && current == DirectionEast {
		return DirectionEast
	}
	if !isEast && current == DirectionWest {
		return DirectionWest
	}
	if isSouth && current == DirectionSouth {
		return DirectionSouth
	}
	if !isSouth && current == DirectionNorth {
		return DirectionNorth
	}

	if isSouth {
		return DirectionSouth
	}
	return DirectionNorth
}
