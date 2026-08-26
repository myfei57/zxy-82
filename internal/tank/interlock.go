package tank

import "tankfarm/internal/model"

type LevelReader interface {
	ReadConfirmed(tankID string) (float64, error)
	ReadRaw(tankID string) (float64, error)
	GaugeOf(tankID string) (string, error)
	IsConfirmed(tankID string) bool
}

func Interlock(tankID string, reader LevelReader) (bool, error) {
	if !reader.IsConfirmed(tankID) {
		return false, model.ErrGaugeNotConfirmed
	}
	gauge, err := reader.GaugeOf(tankID)
	if err != nil {
		return false, err
	}
	if gauge == "" {
		return false, model.ErrGaugeNotConfirmed
	}
	reading, err := reader.ReadConfirmed(tankID)
	if err != nil {
		return false, err
	}
	return reading >= model.HighLimitMM, nil
}
