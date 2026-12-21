package main

import (
	"bytes"
	"fmt"
	"image/color"
	"io"
	"runtime"
	"time"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
	"github.com/griffithsh/magewars/internal/data"
	"github.com/griffithsh/magewars/internal/game"
	"github.com/griffithsh/magewars/internal/graphics"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

func main() {
	archive, err := data.NewArchive()

	f, err := openGameData()
	if err != nil {
		panic(fmt.Errorf("open: %v", err))
	}
	defer f.Close()
	err = archive.Load(f)
	if err != nil {
		panic(fmt.Errorf("load archive: %v", err))
	}
	bus := event.NewBus()
	r := graphics.NewRenderer(archive)
	r.BackgroundColor = color.NRGBA{247, 222, 190, 0xff}
	// r.DebugCollidables = true

	// Load up the initial arena
	level, ok := archive.GetLevel("arena")
	if !ok {
		panic(fmt.Errorf("level \"arena\" was not available"))
	}
	navGrid := game.NewNavGrid(level)

	w := ecs.NewWorld()
	w.Register(game.NewMageAISystem(navGrid))
	w.Register(game.NewCastSystem(bus))
	w.Register(game.NewCharacterStateSystem(archive))
	w.Register(game.NewAnimationSystem(archive))
	w.Register(game.NewSteeringSystem())
	w.Register(game.NewMotionSystem())
	w.Register(game.NewCollisionSystem(bus))
	w.Register(game.NewProjectileSystem(bus))
	w.Register(game.NewCollisionReversionSystem(bus))
	w.Register(ecs.NewExpirySystem())

	_, err = game.LoadLevel(level, w)
	if err != nil {
		panic(fmt.Errorf("couldn't load level: %v\n", err))
	}

	if len(level.Spawns) < 2 {
		panic(fmt.Sprintf("not enough unoccupied spawn points in level %q: need 2, have %d", level.Name, len(level.Spawns)))
	}

	const windowWidth, windowHeight = 1680, 1050

	cam := graphics.NewCamera()
	cam.RefWidth = windowWidth
	cam.RefHeight = windowHeight
	cam.SetBoundsFromLevel(level.PixelWidth(), level.PixelHeight())

	const sampleRate = 44100
	audioCtx := audio.NewContext(sampleRate)
	bgmPlayer := newMP3Player(audioCtx, sampleRate, archive, "take-a-chance.mp3/Take a Chance.mp3", true)
	hitPlayer := newMP3Player(audioCtx, sampleRate, archive, "danse-macabre-big-hit-1.mp3/Danse Macabre - Big Hit 1.mp3", false)
	fireballSFX := decodeWAVBytes(sampleRate, archive, "foom_0.wav/foom_0.wav")

	magewars := &magewars{
		renderer:        r,
		camera:          cam,
		w:               w,
		level:           level,
		alpha:           0.0,
		bgmPlayer:       bgmPlayer,
		hitPlayer:       hitPlayer,
		waitingForStart: runtime.GOOS == "js",
	}
	magewars.reset()

	event.Subscribe(bus, func(evt *game.FireballCastEvent) {
		p := audioCtx.NewPlayerFromBytes(fireballSFX)
		p.SetVolume(0.5)
		p.Play()
	})

	event.Subscribe(bus, func(evt *game.CharacterKilledEvent) {
		magewars.fadingOut = true
		if !magewars.hitPlayed {
			hitPlayer.Play()
			magewars.hitPlayed = true
		}
	})

	if !magewars.waitingForStart {
		bgmPlayer.Play()
	}

	ebiten.SetWindowSize(windowWidth, windowHeight)
	if err := ebiten.RunGame(magewars); err != nil {
		if err == errExitGame {
			fmt.Println("Fare well...")
			return
		}
		panic(err)
	}
}

func newMP3Player(audioCtx *audio.Context, sampleRate int, archive *data.Archive, name string, loop bool) *audio.Player {
	mp3Data, ok := archive.GetMP3(name)
	if !ok {
		panic(fmt.Errorf("soundtrack %q was not available", name))
	}
	stream, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(mp3Data))
	if err != nil {
		panic(fmt.Errorf("decode soundtrack %q: %v", name, err))
	}
	var src io.Reader = stream
	if loop {
		src = audio.NewInfiniteLoop(stream, stream.Length())
	}
	player, err := audioCtx.NewPlayer(src)
	if err != nil {
		panic(fmt.Errorf("create audio player for %q: %v", name, err))
	}
	player.SetVolume(0.5)
	return player
}

func decodeWAVBytes(sampleRate int, archive *data.Archive, name string) []byte {
	wavData, ok := archive.GetWAV(name)
	if !ok {
		panic(fmt.Errorf("sound effect %q was not available", name))
	}
	stream, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(wavData))
	if err != nil {
		panic(fmt.Errorf("decode sound effect %q: %v", name, err))
	}
	pcm, err := io.ReadAll(stream)
	if err != nil {
		panic(fmt.Errorf("read sound effect %q: %v", name, err))
	}
	return pcm
}

func spawnMages(w *ecs.World, level *game.Level) (player, cpu ecs.Entity) {
	player = spawnMage(w, level.Spawns[0], 0.63, 400*time.Millisecond)
	cpu = spawnMage(w, level.Spawns[1], 0.93, 600*time.Millisecond)
	ecs.Add(w, cpu, &game.SimpleMageAI{
		Target:         player,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})
	return player, cpu
}

func spawnMage(w *ecs.World, spawn game.Vector2, mass float64, castCooldown time.Duration) ecs.Entity {
	e := w.CreateEntity()
	ecs.Add(w, e, &game.Position{Center: game.Center{X: spawn.X, Y: spawn.Y}, Layer: 10, Absolute: false})
	ecs.Add(w, e, &game.CharacterState{
		BaseAnimation: "mage-skeleton",
		Facing:        game.DirectionSouth,
		State:         game.StateIdle,
	})
	ecs.Add(w, e, &game.Velocity{})
	ecs.Add(w, e, &game.GroundFriction{
		Drag:     1.0,
		Traction: 1.0,
	})
	ecs.Add(w, e, &game.MovementStats{
		MaxForce:           2000.0,
		BaseResponsiveness: 0.147,
		MaxSpeed:           200.0,
	})
	ecs.Add(w, e, &game.Force{})
	ecs.Add(w, e, &game.Acceleration{})
	ecs.Add(w, e, &game.Mass{Value: mass})
	ecs.Add(w, e, &game.CollidableCircle{
		Radius: 16,
	})
	ecs.Add(w, e, &game.CastCooldown{
		Duration: castCooldown,
	})
	return e
}
