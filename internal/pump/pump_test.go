package pump

import (
	"testing"

	"tankfarm/internal/event"
)

func TestNewPumpState(t *testing.T) {
	p := NewPump("pump-a", "transfer pump A", "valve-inlet", event.NewBus())
	if p.Running() {
		t.Fatal("new pump must not be running")
	}
	if p.ID() != "pump-a" || p.Name() != "transfer pump A" || p.ValveID() != "valve-inlet" {
		t.Fatalf("pump identity mismatch: %+v", p.State())
	}
}

func TestSetpointValidation(t *testing.T) {
	p := NewPump("pump-a", "transfer pump A", "valve-inlet", event.NewBus())
	if err := p.Setpoint(nil, -1); err == nil {
		t.Fatal("expected negative setpoint error")
	}
}
