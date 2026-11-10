package data

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/griffithsh/magewars/internal/game"
)

type asepriteData struct {
	Frames asepriteFrames `json:"frames"`
	Meta   asepriteMeta   `json:"meta"`
}

type asepriteMeta struct {
	Image     string             `json:"image"`
	FrameTags []asepriteFrameTag `json:"frameTags"`
}

type asepriteFrameTag struct {
	Name      string `json:"name"`
	From      int    `json:"from"`
	To        int    `json:"to"`
	Direction string `json:"direction"`
}

type asepriteFrameItem struct {
	Frame            asepriteRect `json:"frame"`
	SpriteSourceSize asepriteRect `json:"spriteSourceSize"`
	Duration         int          `json:"duration"`
}

type asepriteRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type asepriteFrames []asepriteFrameItem

// UnmarshalJSON supports both Aseprite's JSON array format and JSON hash/object format.
func (af *asepriteFrames) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}

	if trimmed[0] == '[' {
		var list []asepriteFrameItem
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return err
		}
		*af = list
		return nil
	}

	if trimmed[0] == '{' {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok := tok.(json.Delim)
		if !ok || delim != '{' {
			return fmt.Errorf("expected '{', got %v", tok)
		}
		var list []asepriteFrameItem
		for dec.More() {
			// Read the frame key (e.g. filename in hash mode)
			if _, err := dec.Token(); err != nil {
				return err
			}
			var item asepriteFrameItem
			if err := dec.Decode(&item); err != nil {
				return err
			}
			list = append(list, item)
		}
		*af = list
		return nil
	}

	return fmt.Errorf("invalid json format for frames")
}

func toGameFrame(texture string, f asepriteFrameItem) game.Frame {
	return game.Frame{
		Texture:  texture,
		X:        f.Frame.X,
		Y:        f.Frame.Y,
		W:        f.Frame.W,
		H:        f.Frame.H,
		XOffset:  f.SpriteSourceSize.X,
		YOffset:  f.SpriteSourceSize.Y,
		Duration: time.Duration(f.Duration) * time.Millisecond,
	}
}

func interpretAseprite(filename string, r io.Reader) (map[string][]game.Frame, error) {
	var data asepriteData
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode aseprite json: %w", err)
	}

	result := make(map[string][]game.Frame)

	for _, tag := range data.Meta.FrameTags {
		if tag.From < 0 || tag.To >= len(data.Frames) || tag.From > tag.To {
			return nil, fmt.Errorf("frameTag %q range [%d, %d] is out of bounds (total frames: %d)", tag.Name, tag.From, tag.To, len(data.Frames))
		}

		var frames []game.Frame
		switch strings.ToLower(tag.Direction) {
		case "reverse":
			for i := tag.To; i >= tag.From; i-- {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
		case "pingpong":
			for i := tag.From; i <= tag.To; i++ {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
			for i := tag.To - 1; i > tag.From; i-- {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
		case "pingpong_reverse", "pingpong-reverse":
			for i := tag.To; i >= tag.From; i-- {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
			for i := tag.From + 1; i < tag.To; i++ {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
		default: // "forward" or unspecified
			for i := tag.From; i <= tag.To; i++ {
				frames = append(frames, toGameFrame(data.Meta.Image, data.Frames[i]))
			}
		}

		key := fmt.Sprintf("%s.%s", strings.TrimSuffix(filename, getExt(filename)), tag.Name)
		result[key] = frames
	}

	return result, nil
}
