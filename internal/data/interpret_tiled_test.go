package data

import (
	"image"
	"strings"
	"testing"

	"github.com/griffithsh/magewars/internal/game"
)

func TestInterpretTMXWithSpawns(t *testing.T) {
	tmxData := `<?xml version="1.0" encoding="UTF-8"?>
<map version="1.10" tiledversion="1.12.2" orientation="orthogonal" renderorder="right-down" width="16" height="32" tilewidth="64" tileheight="64">
 <tileset firstgid="1" source="tileset.tsx"/>
 <layer id="1" name="Base" width="16" height="32">
  <data encoding="csv">
1,1
  </data>
 </layer>
 <objectgroup id="4" name="Spawns">
  <object id="1" name="north" x="128" y="128">
   <point/>
  </object>
  <object id="2" name="south" x="896" y="1920">
   <point/>
  </object>
 </objectgroup>
</map>`

	m, err := interpretTMX(strings.NewReader(tmxData))
	if err != nil {
		t.Fatalf("interpretTMX failed: %v", err)
	}

	if len(m.ObjectGroups) != 1 {
		t.Fatalf("expected 1 objectgroup, got %d", len(m.ObjectGroups))
	}

	og := m.ObjectGroups[0]
	if og.Name != "Spawns" {
		t.Errorf("expected objectgroup name 'Spawns', got %q", og.Name)
	}

	if len(og.Objects) != 2 {
		t.Fatalf("expected 2 objects, got %d", len(og.Objects))
	}

	if og.Objects[0].Name != "north" || og.Objects[0].X != 128 || og.Objects[0].Y != 128 {
		t.Errorf("unexpected first object: %+v", og.Objects[0])
	}

	if og.Objects[1].Name != "south" || og.Objects[1].X != 896 || og.Objects[1].Y != 1920 {
		t.Errorf("unexpected second object: %+v", og.Objects[1])
	}
}

func TestArchiveGetLevelSpawns(t *testing.T) {
	archive := &Archive{
		images:        make(map[string]image.Image),
		animations:    make(map[string][]game.Frame),
		levels:        make(map[string]*game.Level),
		tiledMaps:     make(map[string]*tiledMap),
		tiledTilesets: make(map[string]*tiledTileset),
	}

	archive.tiledMaps["arena.tmx"] = &tiledMap{
		TileWidth:  64,
		TileHeight: 64,
		Width:      2,
		Height:     1,
		Tilesets: []tiledTilesetReference{
			{FirstGid: 1, Source: "tileset.tsx"},
		},
		Layers: []tiledLayer{
			{
				Data: tiledData{
					Content: "1,1",
				},
			},
		},
		ObjectGroups: []tiledObjectGroup{
			{
				Name: "Spawns",
				Objects: []tiledObject{
					{ID: 1, Name: "north", X: 128, Y: 128},
					{ID: 2, Name: "south", X: 896, Y: 1920},
				},
			},
		},
	}

	archive.tiledTilesets["tileset.tsx"] = &tiledTileset{
		TileWidth:  64,
		TileHeight: 64,
		Image: struct {
			Source string `xml:"source,attr"`
			Width  int    `xml:"width,attr"`
			Height int    `xml:"height,attr"`
		}{
			Source: "tileset.png",
			Width:  128,
			Height: 128,
		},
	}

	level, ok := archive.GetLevel("arena")
	if !ok {
		t.Fatalf("failed to get level 'arena'")
	}

	if len(level.Spawns) != 2 {
		t.Fatalf("expected 2 spawns, got %d", len(level.Spawns))
	}

	if level.Spawns[0].X != 128 || level.Spawns[0].Y != 128 {
		t.Errorf("spawn[0] mismatch: got %+v, want {128, 128}", level.Spawns[0])
	}
	if level.Spawns[1].X != 896 || level.Spawns[1].Y != 1920 {
		t.Errorf("spawn[1] mismatch: got %+v, want {896, 1920}", level.Spawns[1])
	}
}
