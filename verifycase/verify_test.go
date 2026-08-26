package verifycase

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/inert"
	"tankfarm/internal/model"
)

type ventRecorder struct {
	open       bool
	closeCalls int
}

func (v *ventRecorder) VentOpen() error {
	v.open = true
	return nil
}

func (v *ventRecorder) VentClose() error {
	v.closeCalls++
	v.open = false
	return nil
}

func (v *ventRecorder) VentIsOpen() bool {
	return v.open
}

func TestTkmInertLatchReset(t *testing.T) {
	bus := event.NewBus()
	svc := inert.NewInert(bus)
	vent := &ventRecorder{}
	if err := svc.Alarm(model.TankIDMain, vent); err != nil {
		t.Fatal(err)
	}
	if !vent.open {
		t.Fatal("alarm should open the vent")
	}
	if err := svc.AlarmClear(model.TankIDMain, vent); err != nil {
		t.Fatal(err)
	}
	if vent.open {
		t.Fatal("vent latch stayed open after the alarm cleared")
	}
	if vent.closeCalls == 0 {
		t.Fatal("alarm clear never closed the vent latch")
	}
}
