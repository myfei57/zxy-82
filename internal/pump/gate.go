package pump

import "tankfarm/internal/model"

type ValvePersister interface {
	PersistValvePositions() error
	LoadValvePosition(id string) (model.ValvePosition, error)
}

type EsdGate interface {
	CloseEsd() error
	EsdClosed() bool
}

type HeaderWriter interface {
	WriteSetpoint(v float64) error
	ReadSetpoint() float64
}
