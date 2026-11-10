package game

import "testing"

func TestDirectionString(t *testing.T) {
	tests := []struct {
		dir  Direction
		want string
	}{
		{DirectionNorth, "north"},
		{DirectionSouth, "south"},
		{DirectionEast, "east"},
		{DirectionWest, "west"},
		{Direction(99), "south"},
	}

	for _, tt := range tests {
		if got := tt.dir.String(); got != tt.want {
			t.Errorf("Direction(%d).String() = %q, want %q", tt.dir, got, tt.want)
		}
	}
}

func TestDirectionFromVector(t *testing.T) {
	// Zero vector retains current
	if got := DirectionFromVector(0, 0, DirectionNorth); got != DirectionNorth {
		t.Errorf("expected DirectionNorth for (0,0), got %v", got)
	}

	// Dominant axes
	if got := DirectionFromVector(0, -1, DirectionSouth); got != DirectionNorth {
		t.Errorf("expected DirectionNorth for (0,-1), got %v", got)
	}
	if got := DirectionFromVector(0, 1, DirectionNorth); got != DirectionSouth {
		t.Errorf("expected DirectionSouth for (0,1), got %v", got)
	}
	if got := DirectionFromVector(1, 0, DirectionNorth); got != DirectionEast {
		t.Errorf("expected DirectionEast for (1,0), got %v", got)
	}
	if got := DirectionFromVector(-1, 0, DirectionNorth); got != DirectionWest {
		t.Errorf("expected DirectionWest for (-1,0), got %v", got)
	}

	// Stronger axis
	if got := DirectionFromVector(2, -1, DirectionSouth); got != DirectionEast {
		t.Errorf("expected DirectionEast for (2,-1), got %v", got)
	}
	if got := DirectionFromVector(1, -2, DirectionSouth); got != DirectionNorth {
		t.Errorf("expected DirectionNorth for (1,-2), got %v", got)
	}

	// Diagonal stickiness: current matches one of the components
	// Moving North+East (1, -1):
	if got := DirectionFromVector(1, -1, DirectionNorth); got != DirectionNorth {
		t.Errorf("expected stickiness to retain DirectionNorth, got %v", got)
	}
	if got := DirectionFromVector(1, -1, DirectionEast); got != DirectionEast {
		t.Errorf("expected stickiness to retain DirectionEast, got %v", got)
	}

	// Moving South+West (-1, 1):
	if got := DirectionFromVector(-1, 1, DirectionWest); got != DirectionWest {
		t.Errorf("expected stickiness to retain DirectionWest, got %v", got)
	}
	if got := DirectionFromVector(-1, 1, DirectionSouth); got != DirectionSouth {
		t.Errorf("expected stickiness to retain DirectionSouth, got %v", got)
	}

	// Diagonal when current matches neither (e.g. was facing West, now moving North-East)
	if got := DirectionFromVector(1, -1, DirectionWest); got != DirectionNorth {
		t.Errorf("expected fallback DirectionNorth for (1,-1) from West, got %v", got)
	}
}
