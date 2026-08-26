package tank

import "tankfarm/internal/model"

type LevelReader interface {
	ReadConfirmed(tankID string) (float64, error)
	ReadRaw(tankID string) (float64, error)
	GaugeOf(tankID string) (string, error)
	IsConfirmed(tankID string) bool
}

func Interlock(tankID string, reader LevelReader) (bool, error) {
	reading, err := reader.ReadRaw(tankID)
	if err != nil {
		return false, err
	}
	return reading >= model.HighLimitMM, nil
}
