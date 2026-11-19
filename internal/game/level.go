package game

import (
	"github.com/griffithsh/magewars/ecs"
)

type Tile struct {
	Texture string
	X, Y    int // Top-left texture coordinate
	W, H    int // width and height
	// Collision is optionally, a center-relative list of verts, anticlockwise
	// order, describing a polygon of impassable area of this Tile.
	Collision []Vector2
}

type PositionedTile struct {
	X, Y float64 // Center of tile in world coordinates
	Ref  *Tile   // Reference to a shared Tile definition so we don't load it into memory repeatedly.
}

type GID int

type Level struct {
	Name       string // might be handy to identify these at some point?
	TileWidth  int
	TileHeight int

	// WidthInTiles and HeightInTiles are the dimensions of the map in tiles,
	// as defined in the Tiled .tmx file.
	WidthInTiles  int
	HeightInTiles int

	// Tiles is currently the full list of all Tiles in the Level, without any
	// layering information. Future usecases may require that we separate this
	// into conventional layers, like a layer for the base ground tiles, a layer
	// for shrubs, rocks, and other things that mages might need to be Y-sorted
	// against, and a layer of things that are always above everything, like
	// uper tree branches.
	Tiles []PositionedTile

	// Tileset is a flattened map of the recipes to create Tiles.
	Tileset map[GID]Tile

	// Spawns holds world-space spawn points extracted from the "Spawns" objectgroup layer.
	Spawns []Vector2
}

// PixelWidth returns the total width of the level in pixels.
func (l *Level) PixelWidth() float64 {
	return float64(l.WidthInTiles * l.TileWidth)
}

// PixelHeight returns the total height of the level in pixels.
func (l *Level) PixelHeight() float64 {
	return float64(l.HeightInTiles * l.TileHeight)
}

// LoadLevel takes a Level as a recipe, and creates Entities with Components
// that fully materialize it. It returns a root Entity that will cleanup the
// level when it is DestroyEntity()-ed.
func LoadLevel(level *Level, w *ecs.World) (ecs.Entity, error) {
	root := w.CreateEntity()

	// for each tile in the map, create an entity with a sprite and position
	// if the tile has collision info, also create a CollidablePolygon
	for _, tile := range level.Tiles {
		e := w.CreateEntity()
		w.Dependency(root, e)

		ecs.Add(w, e, &Position{
			Center: Center{
				X: tile.X,
				Y: tile.Y,
			},
			Layer:    1,
			Absolute: false,
		})
		ecs.Add(w, e, &Sprite{
			Texture: tile.Ref.Texture,
			X:       tile.Ref.X,
			Y:       tile.Ref.Y,
			W:       tile.Ref.W,
			H:       tile.Ref.H,
		})

		if len(tile.Ref.Collision) > 0 {
			ecs.Add(w, e, NewCollidablePolygon(tile.Ref.Collision))
		}
	}

	// Create four boundary wall polygons to prevent entities from leaving the
	// level area. Each wall is a thin rectangle positioned at one edge of the
	// level. Vertices are in counter-clockwise order (same convention as all
	// other collidable polygons) and are center-relative, since the collision
	// system translates them via localToWorld using the entity's Position.
	pw := level.PixelWidth()
	ph := level.PixelHeight()

	const wallThickness = 16.0

	// Wall definitions: center position and half-extents for each wall.
	type wall struct {
		cx, cy float64 // center position in world coords
		hw, hh float64 // half-width and half-height
	}
	walls := []wall{
		{cx: pw / 2, cy: -wallThickness / 2, hw: pw/2 + wallThickness, hh: wallThickness / 2},              // top
		{cx: pw / 2, cy: ph + wallThickness/2, hw: pw/2 + wallThickness, hh: wallThickness / 2},             // bottom
		{cx: -wallThickness / 2, cy: ph / 2, hw: wallThickness / 2, hh: ph/2 + wallThickness},               // left
		{cx: pw + wallThickness/2, cy: ph / 2, hw: wallThickness / 2, hh: ph/2 + wallThickness},              // right
	}

	for _, wall := range walls {
		e := w.CreateEntity()
		w.Dependency(root, e)

		ecs.Add(w, e, &Position{
			Center: Center{
				X: wall.cx,
				Y: wall.cy,
			},
			Layer:    0,
			Absolute: false,
		})

		// CCW rectangle vertices (center-relative), matching the existing
		// collision convention for solid-interior polygons.
		ecs.Add(w, e, NewCollidablePolygon([]Vector2{
			{X: -wall.hw, Y: -wall.hh}, // top-left
			{X: -wall.hw, Y: wall.hh},  // bottom-left
			{X: wall.hw, Y: wall.hh},   // bottom-right
			{X: wall.hw, Y: -wall.hh},  // top-right
		}))
	}

	return root, nil
}
