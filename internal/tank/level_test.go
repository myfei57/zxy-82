package tank

import "testing"

func TestLevelStateAdd(t *testing.T) {
	state := NewLevelState("tank-main", 100)
	state.Add(50)
	state.Add(-30)
	if got := state.Reading(); got != 120 {
		t.Fatalf("expected 120, got %v", got)
	}
}

func TestLevelStateSet(t *testing.T) {
	state := NewLevelState("tank-main", 100)
	state.Set(9000)
	if got := state.Reading(); got != 9000 {
		t.Fatalf("expected 9000, got %v", got)
	}
	if state.TankID() != "tank-main" {
		t.Fatalf("unexpected tank id %q", state.TankID())
	}
}
