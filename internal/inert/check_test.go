package inert

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

func TestCheckWithinBand(t *testing.T) {
	svc := NewInert(event.NewBus())
	if err := svc.SetPressure(model.TankIDMain, model.InertHighKPa-5); err != nil {
		t.Fatal(err)
	}
	ok, err := svc.Check(model.TankIDMain)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected pressure in band to be confirmed")
	}
}

func TestCheckOutOfBand(t *testing.T) {
	svc := NewInert(event.NewBus())
	if err := svc.SetPressure(model.TankIDMain, model.InertLowKPa-20); err != nil {
		t.Fatal(err)
	}
	ok, err := svc.Check(model.TankIDMain)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected low pressure not to be confirmed")
	}
}

func TestCheckUnknownTank(t *testing.T) {
	svc := NewInert(event.NewBus())
	if _, err := svc.Check("missing"); err == nil {
		t.Fatal("expected error for unknown tank")
	}
}
