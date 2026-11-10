package data

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/griffithsh/magewars/internal/game"
)

func TestInterpretAsepriteArrayFormat(t *testing.T) {
	jsonContent := `{
		"frames": [
			{
				"filename": "hero 0.png",
				"frame": { "x": 0, "y": 0, "w": 32, "h": 32 },
				"rotated": false,
				"trimmed": true,
				"spriteSourceSize": { "x": 2, "y": 4, "w": 32, "h": 32 },
				"sourceSize": { "w": 36, "h": 36 },
				"duration": 100
			},
			{
				"filename": "hero 1.png",
				"frame": { "x": 32, "y": 0, "w": 32, "h": 32 },
				"rotated": false,
				"trimmed": true,
				"spriteSourceSize": { "x": 3, "y": 5, "w": 32, "h": 32 },
				"sourceSize": { "w": 36, "h": 36 },
				"duration": 150
			},
			{
				"filename": "hero 2.png",
				"frame": { "x": 64, "y": 0, "w": 32, "h": 32 },
				"rotated": false,
				"trimmed": false,
				"spriteSourceSize": { "x": 0, "y": 0, "w": 32, "h": 32 },
				"sourceSize": { "w": 32, "h": 32 },
				"duration": 200
			}
		],
		"meta": {
			"app": "https://www.aseprite.org/",
			"version": "1.3",
			"image": "hero_sheet.png",
			"format": "RGBA8888",
			"size": { "w": 96, "h": 32 },
			"scale": "1",
			"frameTags": [
				{ "name": "idle", "from": 0, "to": 1, "direction": "forward" },
				{ "name": "attack", "from": 1, "to": 2, "direction": "reverse" }
			]
		}
	}`

	anims, err := interpretAseprite("hero.aseprite.json", strings.NewReader(jsonContent))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(anims) != 2 {
		t.Fatalf("expected 2 animations, got %d", len(anims))
	}

	idle, ok := anims["hero.aseprite.json-idle"]
	if !ok {
		t.Fatalf("expected animation 'hero.aseprite.json-idle' to exist")
	}
	if len(idle) != 2 {
		t.Fatalf("expected 2 frames in idle, got %d", len(idle))
	}

	expectedIdle0 := game.Frame{
		Texture:  "hero_sheet.png",
		X:        0,
		Y:        0,
		W:        32,
		H:        32,
		XOffset:  2,
		YOffset:  4,
		Duration: 100 * time.Millisecond,
	}
	if idle[0] != expectedIdle0 {
		t.Errorf("frame 0 mismatch: got %+v, want %+v", idle[0], expectedIdle0)
	}

	expectedIdle1 := game.Frame{
		Texture:  "hero_sheet.png",
		X:        32,
		Y:        0,
		W:        32,
		H:        32,
		XOffset:  3,
		YOffset:  5,
		Duration: 150 * time.Millisecond,
	}
	if idle[1] != expectedIdle1 {
		t.Errorf("frame 1 mismatch: got %+v, want %+v", idle[1], expectedIdle1)
	}

	// attack is reverse: from 1 to 2 -> frames[2], frames[1]
	attack, ok := anims["hero.aseprite.json-attack"]
	if !ok {
		t.Fatalf("expected animation 'hero.aseprite.json-attack' to exist")
	}
	if len(attack) != 2 {
		t.Fatalf("expected 2 frames in attack, got %d", len(attack))
	}
	if attack[0].Duration != 200*time.Millisecond || attack[0].X != 64 {
		t.Errorf("attack[0] mismatch: got %+v", attack[0])
	}
	if attack[1].Duration != 150*time.Millisecond || attack[1].X != 32 {
		t.Errorf("attack[1] mismatch: got %+v", attack[1])
	}
}

func TestInterpretAsepriteHashFormat(t *testing.T) {
	jsonContent := `{
		"frames": {
			"frame_0": {
				"frame": { "x": 0, "y": 0, "w": 16, "h": 16 },
				"spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
				"duration": 50
			},
			"frame_1": {
				"frame": { "x": 16, "y": 0, "w": 16, "h": 16 },
				"spriteSourceSize": { "x": 0, "y": 0, "w": 16, "h": 16 },
				"duration": 60
			}
		},
		"meta": {
			"image": "sprites.png",
			"frameTags": [
				{ "name": "run", "from": 0, "to": 1, "direction": "forward" }
			]
		}
	}`

	anims, err := interpretAseprite("player.aseprite.json", strings.NewReader(jsonContent))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	run, ok := anims["player.aseprite.json-run"]
	if !ok {
		t.Fatalf("expected 'player.aseprite.json-run' in animations")
	}
	if len(run) != 2 {
		t.Fatalf("expected 2 frames, got %d", len(run))
	}
	if run[0].X != 0 || run[0].Duration != 50*time.Millisecond {
		t.Errorf("run[0] mismatch: %+v", run[0])
	}
	if run[1].X != 16 || run[1].Duration != 60*time.Millisecond {
		t.Errorf("run[1] mismatch: %+v", run[1])
	}
}

func TestInterpretAsepritePingPongDirections(t *testing.T) {
	jsonContent := `{
		"frames": [
			{ "frame": { "x": 0, "y": 0, "w": 10, "h": 10 }, "duration": 10 },
			{ "frame": { "x": 10, "y": 0, "w": 10, "h": 10 }, "duration": 20 },
			{ "frame": { "x": 20, "y": 0, "w": 10, "h": 10 }, "duration": 30 },
			{ "frame": { "x": 30, "y": 0, "w": 10, "h": 10 }, "duration": 40 }
		],
		"meta": {
			"image": "anim.png",
			"frameTags": [
				{ "name": "ping", "from": 0, "to": 3, "direction": "pingpong" },
				{ "name": "ping_rev", "from": 0, "to": 3, "direction": "pingpong_reverse" },
				{ "name": "ping_two", "from": 1, "to": 2, "direction": "pingpong" }
			]
		}
	}`

	anims, err := interpretAseprite("test.aseprite.json", strings.NewReader(jsonContent))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// pingpong from 0 to 3: 0, 1, 2, 3, 2, 1 (6 frames)
	ping := anims["test.aseprite.json-ping"]
	if len(ping) != 6 {
		t.Fatalf("expected 6 frames for pingpong, got %d", len(ping))
	}
	expectedPingX := []int{0, 10, 20, 30, 20, 10}
	for i, expX := range expectedPingX {
		if ping[i].X != expX {
			t.Errorf("ping[%d].X = %d, want %d", i, ping[i].X, expX)
		}
	}

	// pingpong_reverse from 0 to 3: 3, 2, 1, 0, 1, 2 (6 frames)
	pingRev := anims["test.aseprite.json-ping_rev"]
	if len(pingRev) != 6 {
		t.Fatalf("expected 6 frames for pingpong_reverse, got %d", len(pingRev))
	}
	expectedRevX := []int{30, 20, 10, 0, 10, 20}
	for i, expX := range expectedRevX {
		if pingRev[i].X != expX {
			t.Errorf("pingRev[%d].X = %d, want %d", i, pingRev[i].X, expX)
		}
	}

	// pingpong 2 frames: 1 to 2 -> 1, 2 (2 frames)
	pingTwo := anims["test.aseprite.json-ping_two"]
	if len(pingTwo) != 2 {
		t.Fatalf("expected 2 frames for 2-frame pingpong, got %d", len(pingTwo))
	}
	if pingTwo[0].X != 10 || pingTwo[1].X != 20 {
		t.Errorf("unexpected 2-frame pingpong coords: %d, %d", pingTwo[0].X, pingTwo[1].X)
	}
}

func TestInterpretAsepriteErrors(t *testing.T) {
	t.Run("out of bounds to", func(t *testing.T) {
		jsonContent := `{
			"frames": [
				{ "frame": { "x": 0, "y": 0, "w": 10, "h": 10 }, "duration": 10 }
			],
			"meta": {
				"image": "anim.png",
				"frameTags": [
					{ "name": "bad", "from": 0, "to": 5, "direction": "forward" }
				]
			}
		}`
		_, err := interpretAseprite("bad.aseprite.json", strings.NewReader(jsonContent))
		if err == nil {
			t.Fatalf("expected error for out of bounds tag, got nil")
		}
	})

	t.Run("invalid from greater than to", func(t *testing.T) {
		jsonContent := `{
			"frames": [
				{ "frame": { "x": 0, "y": 0, "w": 10, "h": 10 }, "duration": 10 },
				{ "frame": { "x": 10, "y": 0, "w": 10, "h": 10 }, "duration": 10 }
			],
			"meta": {
				"image": "anim.png",
				"frameTags": [
					{ "name": "bad", "from": 1, "to": 0, "direction": "forward" }
				]
			}
		}`
		_, err := interpretAseprite("bad.aseprite.json", strings.NewReader(jsonContent))
		if err == nil {
			t.Fatalf("expected error for from > to, got nil")
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		_, err := interpretAseprite("bad.aseprite.json", strings.NewReader("not json"))
		if err == nil {
			t.Fatalf("expected error for malformed json, got nil")
		}
	})
}

func TestArchiveIntegration(t *testing.T) {
	archive := Archive{
		images:        make(map[string]image.Image),
		animations:    make(map[string][]game.Frame),
		levels:        make(map[string]*game.Level),
		tiledMaps:     make(map[string]*tiledMap),
		tiledTilesets: make(map[string]*tiledTileset),
	}

	jsonContent := `{
		"frames": [
			{ "frame": { "x": 0, "y": 0, "w": 16, "h": 16 }, "duration": 100 },
			{ "frame": { "x": 16, "y": 0, "w": 16, "h": 16 }, "duration": 100 }
		],
		"meta": {
			"image": "mage.png",
			"frameTags": [
				{ "name": "cast", "from": 0, "to": 1, "direction": "forward" }
			]
		}
	}`

	err := archive.interpret("mage.aseprite.json", strings.NewReader(jsonContent))
	if err != nil {
		t.Fatalf("archive.interpret failed: %v", err)
	}

	frames, ok := archive.GetAnimation("mage.aseprite.json-cast")
	if !ok {
		t.Fatalf("GetAnimation('mage.aseprite.json-cast') returned ok=false")
	}
	if len(frames) != 2 {
		t.Fatalf("expected 2 frames, got %d", len(frames))
	}
	if frames[0].Texture != "mage.png" {
		t.Errorf("expected Texture 'mage.png', got %q", frames[0].Texture)
	}

	_, ok = archive.GetAnimation("mage.aseprite.json-nonexistent")
	if ok {
		t.Errorf("expected GetAnimation for nonexistent tag to return ok=false")
	}
}

func TestNewArchiveLoadsEmbeddedAseprite(t *testing.T) {
	archive, err := NewArchive()
	if err != nil {
		t.Fatalf("NewArchive failed: %v", err)
	}

	frames, ok := archive.GetAnimation("mage-skeleton.aseprite.json-run_north")
	if !ok {
		t.Fatalf("GetAnimation('mage-skeleton.aseprite.json-run_north') not found")
	}
	if len(frames) != 3 {
		t.Fatalf("expected 3 frames for run_north, got %d", len(frames))
	}
	if frames[0].Texture != "mage-skeleton-sheet.png" {
		t.Errorf("expected Texture 'mage-skeleton-sheet.png', got %q", frames[0].Texture)
	}
}

