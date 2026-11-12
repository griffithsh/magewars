package graphics

import (
	"math"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
)

// CameraBounds defines min and max world coordinates for camera clamping.
type CameraBounds struct {
	MinX, MinY float64
	MaxX, MaxY float64
	Enabled    bool
}

// Camera represents a 2D viewport camera that frames the game world.
// It tracks a target entity or fixed point with optional smoothing and boundary clamping.
type Camera struct {
	X, Y        float64      // Current world focus coordinates
	Zoom        float64      // Rendering zoom scale
	FollowSpeed float64      // Tracking speed (> 0 for smooth follow, <= 0 for instant snap)
	Target      ecs.Entity   // Entity to track (0 if unattached/manual)
	Offset      game.Vector2 // Offset relative to the target's center
	Bounds      CameraBounds // Optional bounds clamping
}

// NewCamera creates a new Camera with sensible defaults.
func NewCamera() *Camera {
	return &Camera{
		Zoom:        2.0,
		FollowSpeed: 6.0,
	}
}

// Follow sets the target entity and optionally snaps immediately to its position.
func (c *Camera) Follow(w *ecs.World, target ecs.Entity, snap bool) {
	c.Target = target
	if snap && target != 0 {
		if pos := ecs.Get[game.Position](w, target); pos != nil {
			c.X = pos.Center.X + c.Offset.X
			c.Y = pos.Center.Y + c.Offset.Y
		}
	}
}

// SnapTo immediately moves the camera to the specified world coordinates.
func (c *Camera) SnapTo(x, y float64) {
	c.X = x
	c.Y = y
}

// Update updates the camera's focus position towards its target.
func (c *Camera) Update(w *ecs.World, dt time.Duration) {
	if c.Target == 0 {
		return
	}

	targetPos := ecs.Get[game.Position](w, c.Target)
	if targetPos == nil {
		return
	}

	desiredX := targetPos.Center.X + c.Offset.X
	desiredY := targetPos.Center.Y + c.Offset.Y

	delta := dt.Seconds()
	if delta <= 0 || delta > 0.1 {
		delta = 1 / 60.0
	}

	if c.FollowSpeed <= 0 {
		c.X = desiredX
		c.Y = desiredY
	} else {
		factor := 1.0 - math.Exp(-c.FollowSpeed*delta)
		c.X += (desiredX - c.X) * factor
		c.Y += (desiredY - c.Y) * factor
	}

	if c.Bounds.Enabled {
		c.clampToBounds()
	}
}

func (c *Camera) clampToBounds() {
	if c.X < c.Bounds.MinX {
		c.X = c.Bounds.MinX
	} else if c.X > c.Bounds.MaxX {
		c.X = c.Bounds.MaxX
	}
	if c.Y < c.Bounds.MinY {
		c.Y = c.Bounds.MinY
	} else if c.Y > c.Bounds.MaxY {
		c.Y = c.Bounds.MaxY
	}
}
