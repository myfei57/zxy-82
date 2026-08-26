package tank

import (
	"errors"
	"testing"

	"tankfarm/internal/model"
)

// fakeLevelReader is a minimal LevelReader stub for exercising the interlock
// decision logic without wiring up the full level service.
type fakeLevelReader struct {
	reading float64
	err     error
}

func (f fakeLevelReader) ReadConfirmed(string) (float64, error) {
	return f.reading, f.err
}

func TestInterlockBelowHighLimit(t *testing.T) {
	high, err := Interlock("tank-main", fakeLevelReader{reading: model.HighLimitMM - 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if high {
		t.Fatal("expected no trip below high limit")
	}
}

func TestInterlockAtHighLimit(t *testing.T) {
	high, err := Interlock("tank-main", fakeLevelReader{reading: model.HighLimitMM})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !high {
		t.Fatal("expected trip at high limit")
	}
}

// TestInterlockRejectsUnconfirmedGauge is the regression for the stale-reading
// bug: after a gauge switch and before confirmation the interlock must fail
// closed (ErrGaugeNotConfirmed) rather than act on the stale reading.
func TestInterlockRejectsUnconfirmedGauge(t *testing.T) {
	// Even with a reading far above the high limit, an unconfirmed gauge
	// must not trip the interlock off a raw/stale value.
	high, err := Interlock("tank-main", fakeLevelReader{reading: model.HighLimitMM + 1000, err: model.ErrGaugeNotConfirmed})
	if high {
		t.Fatal("interlock must not trip on an unconfirmed gauge")
	}
	if !errors.Is(err, model.ErrGaugeNotConfirmed) {
		t.Fatalf("expected ErrGaugeNotConfirmed, got %v", err)
	}
}
