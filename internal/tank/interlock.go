package tank

import "tankfarm/internal/model"

// LevelReader is the slice of the level service the interlock depends on.
// Only the confirmed reading is admitted; raw reads are intentionally absent
// so the interlock can never act on an unconfirmed gauge.
type LevelReader interface {
	ReadConfirmed(tankID string) (float64, error)
}

// Interlock reports whether the tank level has reached the high limit. It
// reads the confirmed gauge reading only; until a gauge switch is confirmed
// ReadConfirmed returns ErrGaugeNotConfirmed and this function fails closed
// rather than acting on a stale pre-switch reading.
func Interlock(tankID string, reader LevelReader) (bool, error) {
	reading, err := reader.ReadConfirmed(tankID)
	if err != nil {
		return false, err
	}
	return reading >= model.HighLimitMM, nil
}
