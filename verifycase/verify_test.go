package verifycase

import (
	"sync"
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/pump"
	"tankfarm/internal/store"
	"tankfarm/internal/valve"
)

func TestTkmConcurrentPumpSetpoint(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	header := valve.NewHeader(st, bus)
	pumpA := pump.NewPump(model.PumpIDTransferA, "transfer pump A", model.ValveIDInlet, bus)
	pumpB := pump.NewPump(model.PumpIDTransferB, "transfer pump B", model.ValveIDOutlet, bus)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			_ = pumpA.Setpoint(header, 300)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			_ = pumpB.Setpoint(header, 420)
		}
	}()
	wg.Wait()
	got := header.ReadSetpoint()
	if got != 300 && got != 420 {
		t.Fatalf("header setpoint lost its arbitration: %v", got)
	}
}
