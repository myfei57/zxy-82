package inert

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/valve"
)

// fakeVent records each call so assertions can inspect the exact sequence
// without depending on the real Switcher, while still exercising the real
// VentControl implementation via newVentSwitcher.
type fakeVent struct {
	opens   int
	closes  int
	isOpen  bool
	openErr error
}

func (f *fakeVent) VentOpen() error  { f.opens++; f.isOpen = true; return f.openErr }
func (f *fakeVent) VentClose() error { f.closes++; f.isOpen = false; return nil }
func (f *fakeVent) VentIsOpen() bool { return f.isOpen }

// TestAlarmClearClosesVentLatch reproduces the production symptom: after an
// inert alarm is raised (vent opened), resetting the alarm MUST close the vent
// latch unconditionally. The previous implementation gated the close on
// state.Alarm, which AlarmClear had already flipped to false, so the vent
// stayed open and nitrogen kept bleeding off.
func TestAlarmClearClosesVentLatch(t *testing.T) {
	svc := NewInert(event.NewBus())
	vent := &fakeVent{isOpen: false}

	if err := svc.Alarm(model.TankIDMain, vent); err != nil {
		t.Fatalf("Alarm: %v", err)
	}
	if !vent.VentIsOpen() {
		t.Fatal("expected vent opened when alarm raised")
	}

	if err := svc.AlarmClear(model.TankIDMain, vent); err != nil {
		t.Fatalf("AlarmClear: %v", err)
	}
	if vent.VentIsOpen() {
		t.Fatal("vent latch must be closed after alarm reset")
	}
	if vent.closes == 0 {
		t.Fatal("expected VentClose to be called during alarm reset")
	}
}

// TestAlarmClearClosesAlreadyOpenVent uses the real Switcher-backed vent
// to ensure ReleaseVentLatch drives the actual vent valve to closed.
func TestAlarmClearClosesAlreadyOpenVent(t *testing.T) {
	svc := NewInert(event.NewBus())
	sw := valve.NewSwitcher(nil, event.NewBus())
	sw.Register(valve.NewValve(model.ValveIDVent, "vent valve"))

	// Raise alarm -> vent opens.
	if err := svc.Alarm(model.TankIDMain, sw); err != nil {
		t.Fatalf("Alarm: %v", err)
	}
	if !sw.VentIsOpen() {
		t.Fatal("expected vent open after alarm")
	}

	// Reset alarm -> vent must be closed regardless of alarm flag state.
	if err := svc.AlarmClear(model.TankIDMain, sw); err != nil {
		t.Fatalf("AlarmClear: %v", err)
	}
	if sw.VentIsOpen() {
		t.Fatal("vent must be closed after alarm reset")
	}
}

// TestReleaseVentLatchNoOpWhenClosed ensures closing is not attempted when the
// vent is already shut, keeping the reset idempotent.
func TestReleaseVentLatchNoOpWhenClosed(t *testing.T) {
	svc := NewInert(event.NewBus())
	vent := &fakeVent{isOpen: false}
	if err := svc.ReleaseVentLatch(model.TankIDMain, vent); err != nil {
		t.Fatalf("ReleaseVentLatch: %v", err)
	}
	if vent.closes != 0 {
		t.Fatalf("expected no close call when vent already closed, got %d", vent.closes)
	}
}
