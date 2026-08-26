package level

import (
	"errors"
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

// TestGaugeSwitchInvalidatesConfirmation is the regression for the stale-reading
// bug: a gauge switch must revoke confirmation so the interlock cannot act on
// the pre-switch reading until ConfirmGauge accepts the new gauge.
func TestGaugeSwitchInvalidatesConfirmation(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := NewLevel(event.NewBus(), st)

	// Pre-switch state is confirmed.
	if !lv.IsConfirmed(model.TankIDMain) {
		t.Fatal("expected gauge confirmed before switch")
	}

	// Switching revokes confirmation and raises a new confirm sequence.
	if err := lv.GaugeSwitch(model.TankIDMain, "gauge-b"); err != nil {
		t.Fatal(err)
	}
	if lv.IsConfirmed(model.TankIDMain) {
		t.Fatal("gauge must not be confirmed after switch until confirmed")
	}
	if _, err := lv.ReadConfirmed(model.TankIDMain); !errors.Is(err, model.ErrGaugeNotConfirmed) {
		t.Fatalf("expected ErrGaugeNotConfirmed after switch, got %v", err)
	}

	// Confirming accepts the pending switch and re-enables the confirmed read.
	if err := lv.ConfirmGauge(model.TankIDMain); err != nil {
		t.Fatal(err)
	}
	if !lv.IsConfirmed(model.TankIDMain) {
		t.Fatal("expected gauge confirmed after ConfirmGauge")
	}
	if _, err := lv.ReadConfirmed(model.TankIDMain); err != nil {
		t.Fatalf("confirmed read failed after confirm: %v", err)
	}
}

// TestGaugeSwitchReraisesConfirmSeq ensures each switch advances the confirm
// sequence, so a confirm from a prior switch does not silently accept a later one.
func TestGaugeSwitchReraisesConfirmSeq(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := NewLevel(event.NewBus(), st)
	_ = lv.GaugeSwitch(model.TankIDMain, "gauge-b") // seq 1
	if err := lv.ConfirmGauge(model.TankIDMain); err != nil {
		t.Fatal(err)
	}
	if !lv.IsConfirmed(model.TankIDMain) {
		t.Fatal("expected confirmed after first confirm")
	}
	_ = lv.GaugeSwitch(model.TankIDMain, "gauge-c") // seq 2
	// The first confirm must not satisfy the second switch.
	if lv.IsConfirmed(model.TankIDMain) {
		t.Fatal("second switch must invalidate the first confirm")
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
