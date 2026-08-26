package model

type Event struct {
	Type  string
	At    int64
	Value any
}

type ValveEvent struct {
	ValveID  string
	Position string
}

type PumpEvent struct {
	PumpID  string
	Running bool
}

type TankEvent struct {
	NewTankID string
	OldTankID string
}

type InletEvent struct {
	TankID string
	Open   bool
}

type LevelEvent struct {
	TankID  string
	Reading float64
}

type EsdEvent struct {
	TankID  string
	Latched bool
}

type InertEvent struct {
	TankID string
	Alarm  bool
}

type HeaderEvent struct {
	Setpoint float64
}

const (
	EventValvePersisted  = "valve.persisted"
	EventPumpStarted     = "pump.started"
	EventPumpStopped     = "pump.stopped"
	EventEsdClosed       = "esd.closed"
	EventEsdOpened       = "esd.opened"
	EventVentClosed      = "vent.closed"
	EventVentOpened      = "vent.opened"
	EventTankSwitched    = "tank.switched"
	EventInletOpened     = "inlet.opened"
	EventInletReleased   = "inlet.released"
	EventLevelUpdated    = "level.updated"
	EventGaugeSwitched   = "gauge.switched"
	EventRecalibrated    = "level.recalibrated"
	EventLatchSet        = "esd.latch.set"
	EventLatchCleared    = "esd.latch.cleared"
	EventAlarmRaised     = "inert.alarm"
	EventAlarmCleared    = "inert.alarm.cleared"
	EventSetpointWritten = "header.setpoint"
	EventAuditRecorded   = "audit.recorded"
)
