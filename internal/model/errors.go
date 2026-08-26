package model

import "errors"

var (
	ErrValveNotOpen      = errors.New("valve is not open")
	ErrValveNotClosed    = errors.New("valve is not closed")
	ErrNotPersisted      = errors.New("valve state is not persisted")
	ErrInertNotConfirmed = errors.New("inert pressure is not confirmed")
	ErrGaugeNotConfirmed = errors.New("level gauge is not confirmed")
	ErrLatchActive       = errors.New("interlock latch is active")
	ErrEsdNotClosed      = errors.New("esd valve is not closed")
	ErrNewTankNotOpen    = errors.New("new tank valve is not open")
	ErrStoreNotFound     = errors.New("store record not found")
	ErrTooHigh           = errors.New("level is above high limit")
	ErrAlreadyRunning    = errors.New("pump is already running")
	ErrNonPositive       = errors.New("amount must be positive")
	ErrNegativeSetpoint  = errors.New("setpoint must not be negative")
	ErrUnknownTank       = errors.New("unknown tank")
	ErrUnknownPump       = errors.New("unknown pump")
)
