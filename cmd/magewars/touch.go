package main

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type touchLayout struct {
	stickCenterX, stickCenterY float64
	stickRadius, knobRadius    float64
	lockCenterX, lockCenterY   float64
	lockRadius, lockHitRadius  float64
	castCenterX, castCenterY   float64
	castRadius, castHitRadius  float64
}

func computeTouchLayout(screenW, screenH float64) touchLayout {
	minDim := min(screenW, screenH)
	margin := min(max(minDim*0.06, 20), 48)

	stickRadius := min(max(minDim*0.14, 48), 88)
	knobRadius := stickRadius * 0.42
	castRadius := min(max(minDim*0.11, 38), 68)
	lockRadius := min(max(minDim*0.09, 32), 56)

	stickX := margin + stickRadius + 16
	stickY := screenH - margin - stickRadius

	lockX := margin + lockRadius + 12
	lockY := margin + lockRadius

	// Keep the cast button anchored bottom-right to leave space above/left for v4 spell buttons.
	castX := screenW - margin - castRadius - 12
	castY := screenH - margin - castRadius

	return touchLayout{
		stickCenterX:  stickX,
		stickCenterY:  stickY,
		stickRadius:   stickRadius,
		knobRadius:    knobRadius,
		lockCenterX:   lockX,
		lockCenterY:   lockY,
		lockRadius:    lockRadius,
		lockHitRadius: lockRadius * 1.4,
		castCenterX:   castX,
		castCenterY:   castY,
		castRadius:    castRadius,
		castHitRadius: castRadius * 1.35,
	}
}

type touchController struct {
	visible bool

	touchIDs       []ebiten.TouchID
	justPressedIDs []ebiten.TouchID

	stickActive  bool
	stickID      ebiten.TouchID
	stickOriginX float64
	stickOriginY float64
	stickKnobX   float64
	stickKnobY   float64

	lockActive bool
	lockID     ebiten.TouchID

	castActive bool
	castID     ebiten.TouchID
}

func (tc *touchController) update(screenW, screenH float64) (ControllerState, bool) {
	tc.touchIDs = ebiten.AppendTouchIDs(tc.touchIDs[:0])
	tc.justPressedIDs = inpututil.AppendJustPressedTouchIDs(tc.justPressedIDs[:0])
	hasTouch := len(tc.touchIDs) > 0 || len(tc.justPressedIDs) > 0

	// Release any controls whose assigned touch is no longer active.
	if tc.stickActive && !slices.Contains(tc.touchIDs, tc.stickID) {
		tc.stickActive = false
	}
	if tc.lockActive && !slices.Contains(tc.touchIDs, tc.lockID) {
		tc.lockActive = false
	}
	if tc.castActive && !slices.Contains(tc.touchIDs, tc.castID) {
		tc.castActive = false
	}

	if screenW <= 0 || screenH <= 0 {
		return ControllerState{}, hasTouch
	}

	layout := computeTouchLayout(screenW, screenH)

	// Claim newly pressed touches. Check fixed buttons before the left-half floating stick.
	for _, id := range tc.justPressedIDs {
		if (tc.stickActive && id == tc.stickID) ||
			(tc.lockActive && id == tc.lockID) ||
			(tc.castActive && id == tc.castID) {
			continue
		}

		x, y := ebiten.TouchPosition(id)
		fx, fy := float64(x), float64(y)

		if !tc.lockActive && math.Hypot(fx-layout.lockCenterX, fy-layout.lockCenterY) <= layout.lockHitRadius {
			tc.lockActive = true
			tc.lockID = id
		} else if !tc.castActive && math.Hypot(fx-layout.castCenterX, fy-layout.castCenterY) <= layout.castHitRadius {
			tc.castActive = true
			tc.castID = id
		} else if !tc.stickActive && fx < screenW/2 {
			tc.stickActive = true
			tc.stickID = id
			tc.stickOriginX = fx
			tc.stickOriginY = fy
			tc.stickKnobX = fx
			tc.stickKnobY = fy
		}
	}

	var cs ControllerState
	if tc.stickActive {
		x, y := ebiten.TouchPosition(tc.stickID)
		dx := float64(x) - tc.stickOriginX
		dy := float64(y) - tc.stickOriginY
		dist := math.Hypot(dx, dy)

		if dist > layout.stickRadius {
			tc.stickKnobX = tc.stickOriginX + dx*(layout.stickRadius/dist)
			tc.stickKnobY = tc.stickOriginY + dy*(layout.stickRadius/dist)
		} else {
			tc.stickKnobX = float64(x)
			tc.stickKnobY = float64(y)
		}

		nx := dx / layout.stickRadius
		ny := dy / layout.stickRadius
		if nmag := math.Hypot(nx, ny); nmag > 1.0 {
			nx /= nmag
			ny /= nmag
		}
		cs.MoveX, cs.MoveY = scaleStick(nx, ny)
	}

	cs.LockFacing = tc.lockActive
	cs.Cast = tc.castActive

	return cs, hasTouch
}

func (tc *touchController) draw(screen *ebiten.Image) {
	if !tc.visible {
		return
	}

	screenW := float64(screen.Bounds().Dx())
	screenH := float64(screen.Bounds().Dy())
	if screenW <= 0 || screenH <= 0 {
		return
	}

	layout := computeTouchLayout(screenW, screenH)

	ringFill := color.NRGBA{25, 22, 20, 65}
	ringStroke := color.NRGBA{255, 250, 240, 140}
	knobIdle := color.NRGBA{255, 250, 240, 110}
	knobActive := color.NRGBA{255, 250, 240, 190}
	iconColor := color.NRGBA{255, 250, 240, 215}

	// Thumbstick: float at touchdown origin while dragging, rest at default anchor when idle.
	stickX, stickY := layout.stickCenterX, layout.stickCenterY
	knobX, knobY := stickX, stickY
	knobFill := knobIdle
	if tc.stickActive {
		stickX, stickY = tc.stickOriginX, tc.stickOriginY
		knobX, knobY = tc.stickKnobX, tc.stickKnobY
		knobFill = knobActive
	}
	vector.FillCircle(screen, float32(stickX), float32(stickY), float32(layout.stickRadius), ringFill, true)
	vector.StrokeCircle(screen, float32(stickX), float32(stickY), float32(layout.stickRadius), 2, ringStroke, true)
	vector.FillCircle(screen, float32(knobX), float32(knobY), float32(layout.knobRadius), knobFill, true)

	// Facing-lock button above the thumbstick.
	lockFill := color.NRGBA{30, 35, 48, 95}
	lockStroke := ringStroke
	if tc.lockActive {
		lockFill = color.NRGBA{70, 130, 210, 185}
		lockStroke = color.NRGBA{255, 250, 240, 230}
	}
	vector.FillCircle(screen, float32(layout.lockCenterX), float32(layout.lockCenterY), float32(layout.lockRadius), lockFill, true)
	vector.StrokeCircle(screen, float32(layout.lockCenterX), float32(layout.lockCenterY), float32(layout.lockRadius), 2, lockStroke, true)
	drawLockIcon(screen, float32(layout.lockCenterX), float32(layout.lockCenterY), float32(layout.lockRadius), iconColor)

	// Cast button on the right.
	castFill := color.NRGBA{180, 65, 35, 115}
	castStroke := ringStroke
	if tc.castActive {
		castFill = color.NRGBA{235, 95, 40, 195}
		castStroke = color.NRGBA{255, 250, 240, 235}
	}
	vector.FillCircle(screen, float32(layout.castCenterX), float32(layout.castCenterY), float32(layout.castRadius), castFill, true)
	vector.StrokeCircle(screen, float32(layout.castCenterX), float32(layout.castCenterY), float32(layout.castRadius), 2.5, castStroke, true)
	drawFireballIcon(screen, float32(layout.castCenterX), float32(layout.castCenterY), float32(layout.castRadius), iconColor)
}

func drawLockIcon(screen *ebiten.Image, cx, cy, r float32, clr color.NRGBA) {
	bodyW := r * 0.72
	bodyH := r * 0.52
	bodyX := cx - bodyW/2
	bodyY := cy - bodyH*0.18
	vector.FillRect(screen, bodyX, bodyY, bodyW, bodyH, clr, true)

	var shackle vector.Path
	shackleR := bodyW * 0.30
	shackle.Arc(cx, bodyY, shackleR, math.Pi, 2*math.Pi, vector.Clockwise)

	var cs ebiten.ColorScale
	a := float32(clr.A) / 255
	cs.Set(float32(clr.R)/255*a, float32(clr.G)/255*a, float32(clr.B)/255*a, a)
	vector.StrokePath(screen, &shackle, &vector.StrokeOptions{
		Width:   max(2, r*0.11),
		LineCap: vector.LineCapRound,
	}, &vector.DrawPathOptions{
		ColorScale: cs,
		AntiAlias:  true,
	})
}

func drawFireballIcon(screen *ebiten.Image, cx, cy, r float32, clr color.NRGBA) {
	// Stylized flame teardrop pointing up with a brighter inner ember.
	var flame vector.Path
	topY := cy - r*0.50
	baseY := cy + r*0.24
	w := r * 0.38
	flame.MoveTo(cx, topY)
	flame.CubicTo(cx+w*0.55, cy-r*0.22, cx+w*1.15, cy+r*0.02, cx+w*0.85, baseY+r*0.14)
	flame.CubicTo(cx+w*0.55, cy+r*0.52, cx-w*0.55, cy+r*0.52, cx-w*0.85, baseY+r*0.14)
	flame.CubicTo(cx-w*1.15, cy+r*0.02, cx-w*0.55, cy-r*0.22, cx, topY)
	flame.Close()

	var cs ebiten.ColorScale
	a := float32(clr.A) / 255
	cs.Set(float32(clr.R)/255*a, float32(clr.G)/255*a, float32(clr.B)/255*a, a)
	vector.FillPath(screen, &flame, &vector.FillOptions{}, &vector.DrawPathOptions{
		ColorScale: cs,
		AntiAlias:  true,
	})

	vector.FillCircle(screen, cx, cy+r*0.18, r*0.16, color.NRGBA{255, 225, 140, 220}, true)
}
