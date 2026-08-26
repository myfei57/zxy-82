package tank

import "testing"

type fixedSource struct {
	offset float64
}

func (s fixedSource) CurrentOffset(tankID string) float64 {
	return s.offset
}

func TestCapacityEstimateMath(t *testing.T) {
	capacity := NewCapacity("tank-main", fixedSource{offset: 100}, 100)
	got := capacity.Estimate(5200, 10000)
	if got != 4900 {
		t.Fatalf("expected 4900, got %v", got)
	}
}

func TestCapacityEstimateFloor(t *testing.T) {
	capacity := NewCapacity("tank-main", fixedSource{offset: 100}, 100)
	if got := capacity.Estimate(20000, 10000); got != 0 {
		t.Fatalf("expected floor 0, got %v", got)
	}
}
