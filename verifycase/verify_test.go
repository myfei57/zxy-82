package verifycase

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/level"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
	"tankfarm/internal/tank"
)

func TestTkmLevelBaselineFresh(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lv := level.NewLevel(event.NewBus(), st)
	capacity := tank.NewCapacity(model.TankIDMain, lv, 100)
	before := capacity.Estimate(5200, 10000)
	if err := lv.Recalibrate(model.TankIDMain, 300); err != nil {
		t.Fatal(err)
	}
	after := capacity.Estimate(5200, 10000)
	if after != before+200 {
		t.Fatalf("capacity still uses the old offset: before %v after %v", before, after)
	}
}
