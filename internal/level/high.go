package level

import "tankfarm/internal/model"

func (lv *Level) High(tankID string) (bool, error) {
	reading, err := lv.ReadConfirmed(tankID)
	if err != nil {
		return false, err
	}
	return reading >= model.HighLimitMM, nil
}
