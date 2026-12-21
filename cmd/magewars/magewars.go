package main

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"reflect"
	"runtime"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/internal/game"
	"github.com/griffithsh/magewars/internal/graphics"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
	fadingOut          bool
	fadeElapsed        time.Duration
	waitingForStart    bool
	gamepadIDs         []ebiten.GamepadID
	justPressedButtons []ebiten.GamepadButton
	touch              touchController
	splashTitleImg     *ebiten.Image
	splashPromptImg    *ebiten.Image
}

var errExitGame = errors.New("game has completed")

func (m *magewars) Update() error {
	if runtime.GOOS != "js" && ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return errExitGame
	}

	dt := time.Millisecond * 16

	if m.waitingForStart {
		m.camera.Update(m.w, dt)
		touchStart := len(inpututil.AppendJustPressedTouchIDs(m.touch.justPressedIDs[:0])) > 0
		keyStart := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
		padStart := m.anyGamepadButtonJustPressed()
		if touchStart || keyStart || padStart {
			m.waitingForStart = false
			if touchStart {
				m.touch.visible = true
			}
			if m.bgmPlayer != nil {
				m.bgmPlayer.SetVolume(0.5)
				_ = m.bgmPlayer.Rewind()
				m.bgmPlayer.Play()
			}
		}
		return nil
	}

	if ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyR) {
		m.reset()
	}

	tc, hasTouch := m.touch.update(m.camera.ScreenWidth, m.camera.ScreenHeight)
	tcActive := isControllerActive(tc)

	kb := keyboardControllerState()
	kbActive := isControllerActive(kb)

	var gp ControllerState
	gpActive := false
	m.gamepadIDs = ebiten.AppendGamepadIDs(m.gamepadIDs[:0])
	for _, id := range m.gamepadIDs {
		candidate := gamepadControllerState(id)
		if isControllerActive(candidate) {
			gp = candidate
			gpActive = true
			break
		}
	}

	var cs ControllerState
	if tcActive {
		cs = tc
		m.touch.visible = true
	} else if gpActive {
		cs = gp
		m.touch.visible = false
	} else if kbActive {
		cs = kb
		m.touch.visible = false
	} else if hasTouch {
		m.touch.visible = true
	}

	if m.w.Exists(m.camera.Target) {
		ecs.Add(m.w, m.camera.Target, &game.MovementIntent{
			X:          cs.MoveX,
			Y:          cs.MoveY,
			LockFacing: cs.LockFacing,
		})
		ecs.Add(m.w, m.camera.Target, &game.CastIntent{
			Active: cs.Cast,
		})
	}

	if err := m.w.Update(dt); err != nil {
		return fmt.Errorf("Update ECS Systems: %v", err)
	}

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
	if err := m.renderer.Render(m.w, screen, m.camera.X, m.camera.Y, m.camera.Zoom); err != nil {
		panic("Draw frame: " + err.Error())
	}
	if m.waitingForStart {
		m.drawSplash(screen)
		return
	}
	m.touch.draw(screen)
}

func (m *magewars) anyGamepadButtonJustPressed() bool {
	m.gamepadIDs = ebiten.AppendGamepadIDs(m.gamepadIDs[:0])
	for _, id := range m.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			for b := ebiten.StandardGamepadButton(0); b <= ebiten.StandardGamepadButtonMax; b++ {
				if inpututil.IsStandardGamepadButtonJustPressed(id, b) {
					return true
				}
			}
		}
		if len(inpututil.AppendJustPressedGamepadButtons(id, m.justPressedButtons[:0])) > 0 {
			return true
		}
	}
	return false
}

func newDebugTextImage(lines ...string) *ebiten.Image {
	maxLen := 0
	for _, line := range lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	img := ebiten.NewImage(maxLen*6+4, len(lines)*16+4)
	for i, line := range lines {
		ebitenutil.DebugPrintAt(img, line, 2, 2+i*16)
	}
	return img
}

func (m *magewars) drawSplash(screen *ebiten.Image) {
	if m.splashTitleImg == nil {
		m.splashTitleImg = newDebugTextImage("MAGE WARS")
	}
	if m.splashPromptImg == nil {
		m.splashPromptImg = newDebugTextImage(
			"Tap, press Enter/Space, or",
			"any gamepad button to play",
		)
	}

	bounds := screen.Bounds()
	w := float64(bounds.Dx())
	h := float64(bounds.Dy())
	if w <= 0 || h <= 0 {
		return
	}

	vector.FillRect(screen, 0, 0, float32(w), float32(h), color.NRGBA{16, 12, 10, 175}, false)

	titleBounds := m.splashTitleImg.Bounds()
	promptBounds := m.splashPromptImg.Bounds()

	promptScale := math.Floor(min(w*0.85/float64(promptBounds.Dx()), h*0.25/float64(promptBounds.Dy())))
	promptScale = min(max(promptScale, 1), 3)
	titleScale := min(max(promptScale*2, 2), 6)
	if float64(titleBounds.Dx())*titleScale > w*0.9 {
		titleScale = max(1, math.Floor(w*0.9/float64(titleBounds.Dx())))
	}

	titleW := float64(titleBounds.Dx()) * titleScale
	titleH := float64(titleBounds.Dy()) * titleScale
	promptW := float64(promptBounds.Dx()) * promptScale
	promptH := float64(promptBounds.Dy()) * promptScale

	gap := 16.0 * promptScale / 2.0
	totalH := titleH + gap + promptH
	startY := (h - totalH) / 2

	titleOp := &ebiten.DrawImageOptions{}
	titleOp.Filter = ebiten.FilterNearest
	titleOp.GeoM.Scale(titleScale, titleScale)
	titleOp.GeoM.Translate((w-titleW)/2, startY)
	screen.DrawImage(m.splashTitleImg, titleOp)

	promptOp := &ebiten.DrawImageOptions{}
	promptOp.Filter = ebiten.FilterNearest
	promptOp.GeoM.Scale(promptScale, promptScale)
	promptOp.GeoM.Translate((w-promptW)/2, startY+titleH+gap)
	screen.DrawImage(m.splashPromptImg, promptOp)
}

func (m *magewars) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	m.camera.ScreenWidth = float64(outsideWidth)
	m.camera.ScreenHeight = float64(outsideHeight)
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
		if !m.waitingForStart && !m.bgmPlayer.IsPlaying() {
			_ = m.bgmPlayer.Rewind()
			m.bgmPlayer.Play()
		}
	}
}
