package verifycase

import (
	"testing"

	"tankfarm/internal/esd"
	"tankfarm/internal/event"
	"tankfarm/internal/inlet"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
	"tankfarm/internal/valve"
)

func TestTkmEsdLatchRelease(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	latch := valve.NewLatch(st, model.TankIDMain)
	inletSvc := inlet.NewInlet(model.TankIDMain, model.ValveIDInlet, bus, latch)
	tripEsd := esd.NewEsd(model.TankIDMain, bus)
	if err := tripEsd.TestStart(latch); err != nil {
		t.Fatal(err)
	}
	if !latch.Active() {
		t.Fatal("test should latch the esd")
	}
	if err := tripEsd.TestReset(inletSvc); err != nil {
		t.Fatal(err)
	}
	if latch.Active() {
		t.Fatal("esd latch stayed active after the test reset")
	}
	if !inletSvc.OpenState() {
		t.Fatal("fill stayed blocked after the test reset")
	}
}
