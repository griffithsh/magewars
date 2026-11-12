package graphics

import (
	"math"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
)

// CameraBounds defines the world-coordinate rectangle that the camera viewport
// must stay within. When enabled, the camera focus is clamped so that no part
// of the viewport extends beyond these bounds.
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

	// ScreenWidth and ScreenHeight are the current screen dimensions in
	// pixels. They must be kept up to date by the game loop so that bounds
	// clamping can account for the viewport size.
	ScreenWidth, ScreenHeight float64
}

// NewCamera creates a new Camera with sensible defaults.
func NewCamera() *Camera {
	return &Camera{
		Zoom:        2.0,
		FollowSpeed: 6.0,
	}
}

// SetBoundsFromLevel configures camera bounds so the viewport never extends
// beyond the level's pixel dimensions. The level's world-coordinate rectangle
// is [0, 0] to [pixelWidth, pixelHeight].
func (c *Camera) SetBoundsFromLevel(pixelWidth, pixelHeight float64) {
	c.Bounds = CameraBounds{
		MinX:    0,
		MinY:    0,
		MaxX:    pixelWidth,
		MaxY:    pixelHeight,
		Enabled: true,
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
	// The viewport in world units is ScreenWidth/Zoom × ScreenHeight/Zoom.
	// We inset the allowed focus range by half the viewport so the edges of
	// the viewport never extend beyond the level bounds.
	zoom := c.Zoom
	if zoom <= 0 {
		zoom = 1
	}

	halfViewW := 0.0
	halfViewH := 0.0
	if c.ScreenWidth > 0 && c.ScreenHeight > 0 {
		halfViewW = c.ScreenWidth / (2 * zoom)
		halfViewH = c.ScreenHeight / (2 * zoom)
	}

	minX := c.Bounds.MinX + halfViewW
	maxX := c.Bounds.MaxX - halfViewW
	minY := c.Bounds.MinY + halfViewH
	maxY := c.Bounds.MaxY - halfViewH

	// If the level is smaller than the viewport, center the camera on the
	// level rather than producing inverted min/max.
	if minX > maxX {
		minX = (c.Bounds.MinX + c.Bounds.MaxX) / 2
		maxX = minX
	}
	if minY > maxY {
		minY = (c.Bounds.MinY + c.Bounds.MaxY) / 2
		maxY = minY
	}

	if c.X < minX {
		c.X = minX
	} else if c.X > maxX {
		c.X = maxX
	}
	if c.Y < minY {
		c.Y = minY
	} else if c.Y > maxY {
		c.Y = maxY
	}
}
