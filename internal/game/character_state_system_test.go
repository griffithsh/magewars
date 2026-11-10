package game

import (
	"testing"
	"time"

	"github.com/griffithsh/magewars/ecs"
)

type mockAnimationProvider struct {
	available map[string][]Frame
}

func (m *mockAnimationProvider) GetAnimation(name string) ([]Frame, bool) {
	val, ok := m.available[name]
	return val, ok
}

func TestCharacterStateSystem(t *testing.T) {
	provider := &mockAnimationProvider{
		available: map[string][]Frame{
			"mage-skeleton.idle_south": {{Texture: "test.png"}},
			"mage-skeleton.idle_north": {{Texture: "test.png"}},
			"mage-skeleton.run_north":  {{Texture: "test.png"}},
			"mage-skeleton.run_south":  {{Texture: "test.png"}},
		},
	}

	w := ecs.NewWorld()
	sys := NewCharacterStateSystem(provider)
	w.Register(sys)

	e := w.CreateEntity()
	cs := &CharacterState{
		State:         StateIdle,
		Facing:        DirectionSouth,
		BaseAnimation: "mage-skeleton",
	}
	ecs.Add(w, e, cs)
	ecs.Add(w, e, &Velocity{X: 0, Y: 0, Z: 0})
	ecs.Add(w, e, &MovementIntent{X: 0, Y: 0})

	// Initial tick: should set idle_south
	if err := w.Update(16 * time.Millisecond); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	ac := ecs.Get[AnimationCommand](w, e)
	if ac == nil {
		t.Fatalf("expected AnimationCommand to be added")
	}
	if ac.AnimationName != "mage-skeleton.idle_south" {
		t.Errorf("expected AnimationName 'mage-skeleton.idle_south', got %q", ac.AnimationName)
	}

	// Move North
	mi := ecs.Get[MovementIntent](w, e)
	mi.Y = -1.0
	v := ecs.Get[Velocity](w, e)
	v.Y = -50.0

	if err := w.Update(16 * time.Millisecond); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if cs.State != StateRunning {
		t.Errorf("expected StateRunning, got %v", cs.State)
	}
	if cs.Facing != DirectionNorth {
		t.Errorf("expected DirectionNorth, got %v", cs.Facing)
	}
	ac = ecs.Get[AnimationCommand](w, e)
	if ac.AnimationName != "mage-skeleton.run_north" {
		t.Errorf("expected 'mage-skeleton.run_north', got %q", ac.AnimationName)
	}

	// Release keys while still sliding fast (skidding with no skid sprite -> fallback to idle_north)
	mi.Y = 0.0
	if err := w.Update(16 * time.Millisecond); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if cs.State != StateSkidding {
		t.Errorf("expected StateSkidding while sliding, got %v", cs.State)
	}
	if cs.Facing != DirectionNorth {
		t.Errorf("expected DirectionNorth preserved, got %v", cs.Facing)
	}
	ac = ecs.Get[AnimationCommand](w, e)
	if ac.AnimationName != "mage-skeleton.idle_north" {
		t.Errorf("expected fallback 'mage-skeleton.idle_north', got %q", ac.AnimationName)
	}

	// Velocity drops below deadStop (5.0) -> transitions to StateIdle
	v.Y = 0.0
	if err := w.Update(16 * time.Millisecond); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if cs.State != StateIdle {
		t.Errorf("expected StateIdle, got %v", cs.State)
	}
	if cs.Facing != DirectionNorth {
		t.Errorf("expected DirectionNorth preserved, got %v", cs.Facing)
	}
	ac = ecs.Get[AnimationCommand](w, e)
	if ac.AnimationName != "mage-skeleton.idle_north" {
		t.Errorf("expected 'mage-skeleton.idle_north', got %q", ac.AnimationName)
	}

	// Reversing direction against high velocity -> skidding
	v.Y = 50.0   // moving South fast
	mi.Y = -1.0  // pressing North
	if err := w.Update(16 * time.Millisecond); err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	if cs.State != StateSkidding {
		t.Errorf("expected StateSkidding when reversing against velocity, got %v", cs.State)
	}
	if cs.Facing != DirectionNorth {
		t.Errorf("expected Facing North based on intent, got %v", cs.Facing)
	}
}
