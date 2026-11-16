package main

import (
	"fmt"
	"image/color"
	"os"

	"github.com/griffithsh/magewars/ecs"
	"github.com/griffithsh/magewars/event"
	"github.com/griffithsh/magewars/internal/data"
	"github.com/griffithsh/magewars/internal/game"
	"github.com/griffithsh/magewars/internal/graphics"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	archive, err := data.NewArchive()

	f, err := os.Open("./magewars.data")
	if err != nil {
		panic(fmt.Errorf("open: %v", err))
	}
	err = archive.Load(f)
	if err != nil {
		panic(fmt.Errorf("load archive: %v", err))
	}
	bus := event.NewBus()
	r := graphics.NewRenderer(archive)
	r.BackgroundColor = color.NRGBA{247, 222, 190, 0xff}
	r.DebugCollidables = true

	w := ecs.NewWorld()
	w.Register(game.NewCharacterStateSystem(archive))
	w.Register(game.NewAnimationSystem(archive))
	w.Register(game.NewSteeringSystem())
	w.Register(game.NewMotionSystem())
	w.Register(game.NewCollisionSystem(bus))
	w.Register(game.NewProjectileSystem(bus))
	w.Register(game.NewCollisionReversionSystem(bus))
	w.Register(ecs.NewExpirySystem())

	// Load up the initial arena
	level, ok := archive.GetLevel("arena")
	if !ok {
		panic(fmt.Errorf("level \"arena\" was not available"))
	}
	_, err = game.LoadLevel(level, w)
	if err != nil {
		panic(fmt.Errorf("couldn't load level: %v\n", err))
	}
	var e ecs.Entity

	// e = w.CreateEntity()
	// ecs.Add(w, e, &game.Sprite{Texture: "ground-base-tiles.png", X: 0, Y: 0, W: 128, H: 128})
	// ecs.Add(w, e, &game.Position{Center: game.Center{X: 0, Y: 0}, Layer: 1, Absolute: false})
	// // ecs.Add(w, e, &game.Alpha{Value: 0.5})
	// // ecs.Add(w, e, &game.Scale{X: 3.0, Y: 3.0})
	// ecs.Add(w, e, &game.Velocity{X: 30.1, Y: 7.567})
	// ecs.Add(w, e, &game.Force{})
	// ecs.Add(w, e, &game.Acceleration{})
	// ecs.Add(w, e, &game.Mass{Value: 1.0})

	e = w.CreateEntity()
	ecs.Add(w, e, &game.Position{Center: game.Center{X: 32, Y: 32}, Layer: 10, Absolute: false})
	ecs.Add(w, e, &game.CharacterState{
		BaseAnimation: "mage-skeleton",
		Facing:        game.DirectionSouth,
		State:         game.StateIdle,
	})
	ecs.Add(w, e, &game.Sprite{
		Texture: "mage-skeleton-sheet.png",
		W:       64,
		H:       64,
	})
	ecs.Add(w, e, &game.Velocity{X: 0, Y: 0, Z: 0})
	ecs.Add(w, e, &game.GroundFriction{
		Drag:     1.0,
		Traction: 1.0,
	})
	ecs.Add(w, e, &game.MovementStats{
		MaxForce:           2000.0,
		BaseResponsiveness: 0.146,
		MaxSpeed:           111.0,
	})
	ecs.Add(w, e, &game.Force{})
	ecs.Add(w, e, &game.Acceleration{})
	ecs.Add(w, e, &game.Mass{Value: 0.89})

	// ecs.Add(w, e, game.NewCollidablePolygon(
	// 	[]game.Vector2{
	// 		{X: 0, Y: -10},
	// 		{X: -10, Y: 0},
	// 		{X: 0, Y: 10},
	// 		{X: 10, Y: 0},
	// 	}))
	ecs.Add(w, e, &game.CollidableCircle{
		Radius: 16,
	})

	var mi game.MovementIntent
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		mi.Y = 1.0
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		mi.Y = -1.0
	}
	ecs.Add(w, e, &mi)

	cam := graphics.NewCamera()
	cam.Follow(w, e, true)
	cam.SetBoundsFromLevel(level.PixelWidth(), level.PixelHeight())

	magewars := &magewars{
		renderer: r,
		camera:   cam,
		w:        w,
		alpha:    0.0,
	}
	ebiten.SetWindowSize(1680, 1050)
	if err := ebiten.RunGame(magewars); err != nil {
		if err == errExitGame {
			fmt.Println("Fare well...")
			return
		}
		panic(err)
	}
}
