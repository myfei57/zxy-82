package esd

type LatchSetter interface {
	Set() error
}

type ReleaseGate interface {
	Release(tankID string) error
}
