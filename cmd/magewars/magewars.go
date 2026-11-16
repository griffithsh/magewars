package main

import (
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
	"github.com/griffithsh/magewars/internal/graphics"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type magewars struct {
	renderer      *graphics.Renderer
	camera        *graphics.Camera
	w             *ecs.World
	alpha         float64
	shootCooldown time.Duration
}

var errExitGame = errors.New("game has completed")

func (m *magewars) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return errExitGame
	}
	var mi game.MovementIntent
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		mi.Y = -1.0
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		mi.Y = 1.0
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		mi.X = -1.0
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		mi.X = 1.0
	}
	ecs.Add(m.w, m.camera.Target, &mi)

	dt := time.Millisecond * 16

	if m.shootCooldown > 0 {
		m.shootCooldown -= dt
		if m.shootCooldown < 0 {
			m.shootCooldown = 0
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && m.shootCooldown <= 0 {
		m.shootCooldown = 400 * time.Millisecond
		if _, err := game.SpawnFireball(m.w, m.camera.Target); err != nil {
			return fmt.Errorf("spawn fireball: %w", err)
		}
	}

	if err := m.w.Update(dt); err != nil {
		return fmt.Errorf("Update ECS Systems: %v", err)
	}

	// Keep the camera's viewport dimensions current for bounds clamping.
	sw, sh := ebiten.WindowSize()
	m.camera.ScreenWidth = float64(sw)
	m.camera.ScreenHeight = float64(sh)

	m.camera.Update(m.w, dt)
	m.alpha += 0.01
	if m.alpha > 1.0 {
		m.alpha = 0.0
	}
	found := m.w.Query(reflect.TypeOf((*game.Alpha)(nil)))
	if found == nil || len(found) == 0 {
		return nil
	}
	e := found[0]
	alpha := ecs.Get[game.Alpha](m.w, e)
	alpha.Value = m.alpha
	return nil
}

func (m *magewars) Draw(screen *ebiten.Image) {
	w, h := ebiten.WindowSize()

	// In the original implementation of this in squads, the window size was
	// passed down to Renderer.Render, probably redundantly. If this ever
	// panics, then it wasn't redundant, the screen that ebiten gives us was a
	// different size to the "WindowSize" that ebiten also provides. Go back to
	// the original implementation and investigate why.
	screenW, screenH := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	if w != int(screenW) || h != int(screenH) {
		panic(fmt.Sprintf("mismatched sizes: %dx%d vs %dx%d", w, h, int(screenW), int(screenH)))
	}

	if err := m.renderer.Render(m.w, screen, m.camera.X, m.camera.Y, m.camera.Zoom); err != nil {
		panic("Draw frame: " + err.Error())
	}
}

func (m *magewars) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}
