package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ControllerState represents the canonical controller input state.
type ControllerState struct {
	MoveX      float64
	MoveY      float64
	Cast       bool
	LockFacing bool
}

func keyboardControllerState() ControllerState {
	var cs ControllerState
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		cs.MoveY = -1.0
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		cs.MoveY = 1.0
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		cs.MoveX = -1.0
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		cs.MoveX = 1.0
	}

	if cs.MoveX != 0 && cs.MoveY != 0 {
		l := math.Hypot(cs.MoveX, cs.MoveY)
		cs.MoveX /= l
		cs.MoveY /= l
	}

	cs.Cast = ebiten.IsKeyPressed(ebiten.KeySpace)
	cs.LockFacing = ebiten.IsKeyPressed(ebiten.KeyShift)
	return cs
}

const (
	stickDeadzone      = 0.15
	stickOuterDeadzone = 0.85
)

func isControllerActive(cs ControllerState) bool {
	return cs.MoveX != 0 || cs.MoveY != 0 || cs.Cast || cs.LockFacing
}

func scaleStick(x, y float64) (float64, float64) {
	mag := math.Hypot(x, y)
	if mag < stickDeadzone {
		return 0, 0
	}
	// Rescale [stickDeadzone, stickOuterDeadzone] -> [0.0, 1.0], snapping >= stickOuterDeadzone to 1.0.
	scaled := min(1.0, (mag-stickDeadzone)/(stickOuterDeadzone-stickDeadzone))
	return (x / mag) * scaled, (y / mag) * scaled
}

func anyStandardButtonPressed(id ebiten.GamepadID, buttons ...ebiten.StandardGamepadButton) bool {
	for _, b := range buttons {
		if ebiten.IsStandardGamepadButtonPressed(id, b) {
			return true
		}
	}
	return false
}

func gamepadControllerState(id ebiten.GamepadID) ControllerState {
	var x, y float64
	var cast, lockFacing bool

	if ebiten.IsStandardGamepadLayoutAvailable(id) {
		x = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		y = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		cast = anyStandardButtonPressed(id,
			ebiten.StandardGamepadButtonRightBottom,
			ebiten.StandardGamepadButtonRightRight,
			ebiten.StandardGamepadButtonRightLeft,
			ebiten.StandardGamepadButtonRightTop,
		)
		lockFacing = anyStandardButtonPressed(id,
			ebiten.StandardGamepadButtonFrontTopLeft,
			ebiten.StandardGamepadButtonFrontBottomLeft,
			ebiten.StandardGamepadButtonFrontTopRight,
			ebiten.StandardGamepadButtonFrontBottomRight,
		)
	} else {
		if ebiten.GamepadAxisCount(id) >= 2 {
			x = ebiten.GamepadAxisValue(id, 0)
			y = ebiten.GamepadAxisValue(id, 1)
		}
		n := min(4, ebiten.GamepadButtonCount(id))
		for i := 0; i < n; i++ {
			if ebiten.IsGamepadButtonPressed(id, ebiten.GamepadButton(i)) {
				cast = true
				break
			}
		}
	}

	x, y = scaleStick(x, y)

	// Fall back to D-pad when the left stick is within the deadzone.
	if x == 0 && y == 0 && ebiten.IsStandardGamepadLayoutAvailable(id) {
		if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) {
			y = -1.0
		} else if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) {
			y = 1.0
		}
		if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft) {
			x = -1.0
		} else if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftRight) {
			x = 1.0
		}
		if x != 0 && y != 0 {
			l := math.Hypot(x, y)
			x /= l
			y /= l
		}
	}

	return ControllerState{
		MoveX:      x,
		MoveY:      y,
		Cast:       cast,
		LockFacing: lockFacing,
	}
}
