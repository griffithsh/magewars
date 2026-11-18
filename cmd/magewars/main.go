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

	// Create a CPU-controlled mage
	e = w.CreateEntity()
	ecs.Add(w, e, &game.Position{Center: game.Center{X: 32, Y: 320}, Layer: 10, Absolute: false})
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
		BaseResponsiveness: 0.146,
		MaxSpeed:           111.0,
	})
	ecs.Add(w, e, &game.Force{})
	ecs.Add(w, e, &game.Acceleration{})
	ecs.Add(w, e, &game.Mass{Value: 0.89})

	ecs.Add(w, e, &game.CollidableCircle{
		Radius: 16,
	})
	ecs.Add(w, e, &game.MovementIntent{})

	// Create a player-controlled mage
	e = w.CreateEntity()
	ecs.Add(w, e, &game.Position{Center: game.Center{X: 32, Y: 32}, Layer: 10, Absolute: false})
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
		BaseResponsiveness: 0.146,
		MaxSpeed:           111.0,
	})
	ecs.Add(w, e, &game.Force{})
	ecs.Add(w, e, &game.Acceleration{})
	ecs.Add(w, e, &game.Mass{Value: 0.89})

	ecs.Add(w, e, &game.CollidableCircle{
		Radius: 16,
	})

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
