package tank

type Summary struct {
	TankID    string
	Name      string
	Capacity  float64
	Reading   float64
	Remaining float64
}

func BuildSummary(t *Tank, level *LevelState, capacity float64) Summary {
	reading := level.Reading()
	remain := capacity - reading
	if remain < 0 {
		remain = 0
	}
	return Summary{
		TankID:    t.ID(),
		Name:      t.Name(),
		Capacity:  capacity,
		Reading:   reading,
		Remaining: remain,
	}
}
