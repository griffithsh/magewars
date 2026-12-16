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
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const bgmFadeDuration = 800 * time.Millisecond

type magewars struct {
	renderer    *graphics.Renderer
	camera      *graphics.Camera
	w           *ecs.World
	level       *game.Level
	alpha       float64
	bgmPlayer   *audio.Player
	hitPlayer   *audio.Player
	hitPlayed   bool
	fadingOut   bool
	fadeElapsed time.Duration
	gamepadIDs  []ebiten.GamepadID
}

var errExitGame = errors.New("game has completed")

func (m *magewars) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return errExitGame
	}

	if ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyR) {
		m.reset()
	}

	if m.w.Exists(m.camera.Target) {
		cs := keyboardControllerState()
		m.gamepadIDs = ebiten.AppendGamepadIDs(m.gamepadIDs[:0])
		for _, id := range m.gamepadIDs {
			gp := gamepadControllerState(id)
			if gp.MoveX != 0 || gp.MoveY != 0 || gp.Cast || gp.LockFacing {
				cs = gp
				break
			}
		}
		ecs.Add(m.w, m.camera.Target, &game.MovementIntent{
			X:          cs.MoveX,
			Y:          cs.MoveY,
			LockFacing: cs.LockFacing,
		})
		ecs.Add(m.w, m.camera.Target, &game.CastIntent{
			Active: cs.Cast,
		})
	}

	dt := time.Millisecond * 16

	if err := m.w.Update(dt); err != nil {
		return fmt.Errorf("Update ECS Systems: %v", err)
	}

	// Keep the camera's viewport dimensions current for bounds clamping.
	sw, sh := ebiten.WindowSize()
	m.camera.ScreenWidth = float64(sw)
	m.camera.ScreenHeight = float64(sh)

	m.camera.Update(m.w, dt)

	if m.fadingOut && m.bgmPlayer != nil {
		m.fadeElapsed += dt
		t := min(1.0, m.fadeElapsed.Seconds()/bgmFadeDuration.Seconds())
		m.bgmPlayer.SetVolume(0.5 * (1.0 - t))
		if t >= 1.0 {
			m.bgmPlayer.Pause()
			m.fadingOut = false
		}
	}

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

func (m *magewars) reset() {
	toDestroy := m.w.QueryAny(
		reflect.TypeOf((*game.CharacterState)(nil)),
		reflect.TypeOf((*game.Projectile)(nil)),
	)
	for _, e := range toDestroy {
		m.w.DestroyEntity(e)
	}

	player, _ := spawnMages(m.w, m.level)
	m.camera.Follow(m.w, player, true)

	m.fadingOut = false
	m.fadeElapsed = 0
	m.hitPlayed = false
	if m.hitPlayer != nil {
		m.hitPlayer.Pause()
		_ = m.hitPlayer.Rewind()
	}
	if m.bgmPlayer != nil {
		m.bgmPlayer.SetVolume(0.5)
		if !m.bgmPlayer.IsPlaying() {
			_ = m.bgmPlayer.Rewind()
			m.bgmPlayer.Play()
		}
	}
}
