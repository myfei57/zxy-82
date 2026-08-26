package tank

type OffsetSource interface {
	CurrentOffset(tankID string) float64
}

type Capacity struct {
	tankID string
	source OffsetSource
}

func NewCapacity(tankID string, source OffsetSource, initial float64) *Capacity {
	return &Capacity{tankID: tankID, source: source}
}

func (c *Capacity) Estimate(reading float64, capacity float64) float64 {
	offset := c.source.CurrentOffset(c.tankID)
	net := reading - offset
	if net < 0 {
		net = 0
	}
	remain := capacity - net
	if remain < 0 {
		remain = 0
	}
	return remain
}
