package verifycase

import (
	"sync"
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/level"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
	"tankfarm/internal/tank"
)

func TestTkmConcurrentLevelUpdate(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := level.NewLevel(event.NewBus(), st)
	target := tank.NewLevelState(model.TankIDMain, 5000)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = lv.UpdateFill(model.TankIDMain, 1, target)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = lv.UpdateDraw(model.TankIDMain, 1, target)
			}
		}()
	}
	wg.Wait()
	net := target.Reading() - 5000
	if net != 0 {
		t.Fatalf("level drifted from concurrent fill/draw: net %v", net)
	}
}
