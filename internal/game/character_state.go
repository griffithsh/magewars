package game

// LocomotionState represents the current physical movement action of an entity.
type LocomotionState int

const (
	StateIdle LocomotionState = iota
	StateRunning
	StateSkidding
)

func (s LocomotionState) String() string {
	switch s {
	case StateRunning:
		return "run"
	case StateSkidding:
		return "skid"
	default:
		return "idle"
	}
}

// CharacterState is a Component that tracks a character's locomotion state,
// facing direction, and base animation prefix.
type CharacterState struct {
	State         LocomotionState
	Facing        Direction
	BaseAnimation string
}
