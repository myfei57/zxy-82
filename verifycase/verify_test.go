package verifycase

import (
	"errors"
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/level"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
	"tankfarm/internal/tank"
)

func TestTkmLevelOrder(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := level.NewLevel(event.NewBus(), st)
	if err := lv.GaugeSwitch(model.TankIDMain, "gauge-b"); err != nil {
		t.Fatal(err)
	}
	high, err := tank.Interlock(model.TankIDMain, lv)
	if !errors.Is(err, model.ErrGaugeNotConfirmed) {
		t.Fatalf("interlock used the reading before the gauge switch was confirmed: %v", err)
	}
	if high {
		t.Fatal("interlock tripped on an unconfirmed gauge")
	}
	if err := lv.ConfirmGauge(model.TankIDMain); err != nil {
		t.Fatal(err)
	}
	if _, err := tank.Interlock(model.TankIDMain, lv); err != nil {
		t.Fatalf("interlock failed after confirmation: %v", err)
	}
}
