package level

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
)

func TestGaugeSwitchAndConfirm(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := NewLevel(event.NewBus(), st)
	if err := lv.GaugeSwitch(model.TankIDMain, "gauge-b"); err != nil {
		t.Fatal(err)
	}
	if err := lv.ConfirmGauge(model.TankIDMain); err != nil {
		t.Fatal(err)
	}
	if _, err := lv.ReadConfirmed(model.TankIDMain); err != nil {
		t.Fatalf("confirmed read failed: %v", err)
	}
	gauge, err := lv.GaugeOf(model.TankIDMain)
	if err != nil {
		t.Fatal(err)
	}
	if gauge != "gauge-b" {
		t.Fatalf("expected gauge-b, got %q", gauge)
	}
}

func TestRawReadAlwaysAvailable(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := NewLevel(event.NewBus(), st)
	if err := lv.GaugeSwitch(model.TankIDMain, "gauge-c"); err != nil {
		t.Fatal(err)
	}
	if _, err := lv.ReadRaw(model.TankIDMain); err != nil {
		t.Fatalf("raw read failed: %v", err)
	}
}
