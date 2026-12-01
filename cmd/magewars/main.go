package main

import (
	"fmt"
	"image/color"
	"os"
	"time"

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
	// r.DebugCollidables = true

	// Load up the initial arena
	level, ok := archive.GetLevel("arena")
	if !ok {
		panic(fmt.Errorf("level \"arena\" was not available"))
	}
	navGrid := game.NewNavGrid(level)

	w := ecs.NewWorld()
	w.Register(game.NewMageAISystem(navGrid))
	w.Register(game.NewCastSystem())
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

	// Create a player-controlled mage
	player := w.CreateEntity()
	ecs.Add(w, player, &game.Position{Center: game.Center{X: level.Spawns[0].X, Y: level.Spawns[0].Y}, Layer: 10, Absolute: false})
	ecs.Add(w, player, &game.CharacterState{
		BaseAnimation: "mage-skeleton",
		Facing:        game.DirectionSouth,
		State:         game.StateIdle,
	})
	ecs.Add(w, player, &game.Velocity{})
	ecs.Add(w, player, &game.GroundFriction{
		Drag:     1.0,
		Traction: 1.0,
	})
	ecs.Add(w, player, &game.MovementStats{
		MaxForce:           2000.0,
		BaseResponsiveness: 0.147,
		MaxSpeed:           200.0,
	})
	ecs.Add(w, player, &game.Force{})
	ecs.Add(w, player, &game.Acceleration{})
	ecs.Add(w, player, &game.Mass{Value: 0.63})
	ecs.Add(w, player, &game.CollidableCircle{
		Radius: 16,
	})
	ecs.Add(w, player, &game.CastCooldown{
		Duration: 400 * time.Millisecond,
	})

	// Create a CPU-controlled mage
	cpu := w.CreateEntity()
	ecs.Add(w, cpu, &game.Position{Center: game.Center{X: level.Spawns[1].X, Y: level.Spawns[1].Y}, Layer: 10, Absolute: false})
	ecs.Add(w, cpu, &game.CharacterState{
		BaseAnimation: "mage-skeleton",
		Facing:        game.DirectionSouth,
		State:         game.StateIdle,
	})
	ecs.Add(w, cpu, &game.Velocity{})
	ecs.Add(w, cpu, &game.GroundFriction{
		Drag:     1.0,
		Traction: 1.0,
	})
	ecs.Add(w, cpu, &game.MovementStats{
		MaxForce:           2000.0,
		BaseResponsiveness: 0.147,
		MaxSpeed:           200.0,
	})
	ecs.Add(w, cpu, &game.Force{})
	ecs.Add(w, cpu, &game.Acceleration{})
	ecs.Add(w, cpu, &game.Mass{Value: 0.93})
	ecs.Add(w, cpu, &game.CollidableCircle{
		Radius: 16,
	})
	ecs.Add(w, cpu, &game.CastCooldown{
		Duration: 600 * time.Millisecond,
	})
	ecs.Add(w, cpu, &game.SimpleMageAI{
		Target:         player,
		MinRange:       90,
		MaxRange:       240,
		AlignTolerance: 20,
	})

	cam := graphics.NewCamera()
	cam.Follow(w, player, true)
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
