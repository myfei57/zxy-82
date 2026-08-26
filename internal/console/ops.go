package console

import (
	"fmt"

	"tankfarm/internal/audit"
	"tankfarm/internal/config"
	"tankfarm/internal/esd"
	"tankfarm/internal/event"
	"tankfarm/internal/inert"
	"tankfarm/internal/inlet"
	"tankfarm/internal/level"
	"tankfarm/internal/model"
	"tankfarm/internal/pump"
	"tankfarm/internal/store"
	"tankfarm/internal/tank"
	"tankfarm/internal/valve"
)

type Services struct {
	Cfg        config.Config
	Store      *store.Store
	Bus        *event.Bus
	Valves     *valve.Switcher
	Header     *valve.Header
	Latch      *valve.Latch
	Arbiter    *pump.HeaderArbiter
	Pumps      map[string]*pump.Pump
	Inlet      *inlet.Inlet
	Inert      *inert.Inert
	Level      *level.Level
	LevelState *tank.LevelState
	Capacity   *tank.Capacity
	MainTank   *tank.Tank
	NewTank    *tank.Tank
	OldTank    *tank.Tank
	Esd        *esd.Esd
	Audit      *audit.Auditor
}

func BuildServices(cfg config.Config) (*Services, error) {
	st, err := store.NewStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	b := event.NewBus()
	switcher := valve.NewSwitcher(st, b)
	switcher.Register(valve.NewValve(model.ValveIDInlet, "inlet valve"))
	switcher.Register(valve.NewValve(model.ValveIDOutlet, "outlet valve"))
	switcher.Register(valve.NewValve(model.ValveIDEsd, "esd valve"))
	switcher.Register(valve.NewValve(model.ValveIDVent, "vent valve"))
	switcher.Register(valve.NewValve(model.ValveIDNewTank, "new tank valve"))
	switcher.Register(valve.NewValve(model.ValveIDOldTank, "old tank valve"))
	header := valve.NewHeader(st, b)
	latch := valve.NewLatch(st, model.TankIDMain)
	arbiter := pump.NewHeaderArbiter(header, b)
	pumpA := pump.NewPump(model.PumpIDTransferA, "transfer pump A", model.ValveIDInlet, b)
	pumpB := pump.NewPump(model.PumpIDTransferB, "transfer pump B", model.ValveIDOutlet, b)
	inletSvc := inlet.NewInlet(model.TankIDMain, model.ValveIDInlet, b, latch)
	inertSvc := inert.NewInert(b)
	levelSvc := level.NewLevel(b, st)
	levelState := tank.NewLevelState(model.TankIDMain, 5200)
	capacity := tank.NewCapacity(model.TankIDMain, levelSvc, 100)
	mainTank := tank.NewTank(model.TankIDMain, "main tank", 10000)
	newTank := tank.NewTank(model.TankIDNew, "new tank", 10000)
	oldTank := tank.NewTank(model.TankIDOld, "old tank", 10000)
	esdSvc := esd.NewEsd(model.TankIDMain, b)
	auditor := audit.NewAuditor(st, b)
	return &Services{
		Cfg:        cfg,
		Store:      st,
		Bus:        b,
		Valves:     switcher,
		Header:     header,
		Latch:      latch,
		Arbiter:    arbiter,
		Pumps:      map[string]*pump.Pump{model.PumpIDTransferA: pumpA, model.PumpIDTransferB: pumpB},
		Inlet:      inletSvc,
		Inert:      inertSvc,
		Level:      levelSvc,
		LevelState: levelState,
		Capacity:   capacity,
		MainTank:   mainTank,
		NewTank:    newTank,
		OldTank:    oldTank,
		Esd:        esdSvc,
		Audit:      auditor,
	}, nil
}

func (s *Services) StartPump(pumpID string) error {
	p, ok := s.Pumps[pumpID]
	if !ok {
		return model.ErrUnknownPump
	}
	if err := p.Start(s.Valves); err != nil {
		return err
	}
	return s.Audit.Record(model.EventPumpStarted, p.ID(), "pump started")
}

func (s *Services) OpenInlet(tankID string) error {
	if err := s.Inlet.Open(tankID, s.Inert, s.Valves); err != nil {
		return err
	}
	return s.Audit.Record(model.EventInletOpened, tankID, "inlet opened")
}

func (s *Services) RefillInlet(tankID string) error {
	if err := s.Inlet.Refill(tankID, s.Inert, s.Valves); err != nil {
		return err
	}
	return s.Audit.Record(model.EventInletOpened, tankID, "inlet refilled")
}

func (s *Services) FillTank(tankID string, amount float64) error {
	if err := s.Inlet.Fill(tankID, s.Inert, s.Valves); err != nil {
		return err
	}
	if err := s.Level.UpdateFill(tankID, amount, s.LevelState); err != nil {
		return err
	}
	return s.Audit.Record(model.EventLevelUpdated, tankID, "fill")
}

func (s *Services) DrawTank(tankID string, amount float64) error {
	if err := s.Level.UpdateDraw(tankID, amount, s.LevelState); err != nil {
		return err
	}
	return s.Audit.Record(model.EventLevelUpdated, tankID, "draw")
}

func (s *Services) TripEsd() error {
	high, err := tank.Interlock(s.Esd.TankID(), s.Level)
	if err != nil {
		return err
	}
	if !high {
		return nil
	}
	if err := s.Esd.Trip(s.Level, s.Valves, s.Pumps[model.PumpIDTransferA]); err != nil {
		return err
	}
	return s.Audit.Record(model.EventEsdClosed, s.Esd.TankID(), "trip")
}

func (s *Services) ReTripEsd() error {
	high, err := tank.Interlock(s.Esd.TankID(), s.Level)
	if err != nil {
		return err
	}
	if !high {
		return nil
	}
	if err := s.Esd.ReTrip(s.Level, s.Valves, s.Pumps[model.PumpIDTransferA]); err != nil {
		return err
	}
	return s.Audit.Record(model.EventEsdClosed, s.Esd.TankID(), "re-trip")
}

func (s *Services) ChangeTank() error {
	if err := tank.Handoff(s.Bus, s.Valves, s.NewTank, s.OldTank); err != nil {
		return err
	}
	return s.Audit.Record(model.EventTankSwitched, s.NewTank.ID(), "changeover")
}

func (s *Services) RetryChangeTank() error {
	if err := tank.RetryHandoff(s.Bus, s.Valves, s.NewTank, s.OldTank); err != nil {
		return err
	}
	return s.Audit.Record(model.EventTankSwitched, s.NewTank.ID(), "retry changeover")
}

func (s *Services) SwitchGauge(tankID string, gaugeID string) error {
	if err := s.Level.GaugeSwitch(tankID, gaugeID); err != nil {
		return err
	}
	return s.Audit.Record(model.EventGaugeSwitched, tankID, "gauge switch")
}

func (s *Services) ConfirmGauge(tankID string) error {
	return s.Level.ConfirmGauge(tankID)
}

func (s *Services) Recalibrate(tankID string, offset float64) error {
	if err := s.Level.Recalibrate(tankID, offset); err != nil {
		return err
	}
	return s.Audit.Record(model.EventRecalibrated, tankID, fmt.Sprintf("offset %.1f", offset))
}

func (s *Services) SetHeaderSetpoint(pumpID string, v float64) error {
	if err := s.Arbiter.Write(pumpID, v); err != nil {
		return err
	}
	if p, ok := s.Pumps[pumpID]; ok {
		_ = p.Setpoint(s.Header, v)
	}
	return s.Audit.Record(model.EventSetpointWritten, "", fmt.Sprintf("header %.1f", v))
}

func (s *Services) RampPump(pumpID string, v float64) error {
	p, ok := s.Pumps[pumpID]
	if !ok {
		return model.ErrUnknownPump
	}
	if err := p.Setpoint(s.Header, v); err != nil {
		return err
	}
	return s.Audit.Record(model.EventSetpointWritten, pumpID, fmt.Sprintf("setpoint %.1f", v))
}

func (s *Services) AlarmInert(tankID string) error {
	if err := s.Inert.Alarm(tankID, s.Valves); err != nil {
		return err
	}
	return s.Audit.Record(model.EventAlarmRaised, tankID, "inert alarm")
}

func (s *Services) ClearInertAlarm(tankID string) error {
	if err := s.Inert.AlarmClear(tankID, s.Valves); err != nil {
		return err
	}
	return s.Audit.Record(model.EventAlarmCleared, tankID, "inert alarm cleared")
}

func (s *Services) SetInertPressure(tankID string, pressure float64) error {
	if err := s.Inert.SetPressure(tankID, pressure); err != nil {
		return err
	}
	return s.Audit.Record(model.EventAlarmRaised, tankID, fmt.Sprintf("pressure %.1f", pressure))
}

func (s *Services) TestEsd() error {
	if err := s.Esd.TestStart(s.Latch); err != nil {
		return err
	}
	return s.Audit.Record(model.EventLatchSet, s.Esd.TankID(), "esd test")
}

func (s *Services) ResetEsd() error {
	if err := s.Esd.TestReset(s.Inlet); err != nil {
		return err
	}
	if err := s.Valves.ESDOpen(); err != nil {
		return err
	}
	return s.Audit.Record(model.EventLatchCleared, s.Esd.TankID(), "esd reset")
}

func (s *Services) Restore() error {
	if !s.Store.Exists(store.SnapshotKey()) {
		return nil
	}
	snap, err := s.Store.ReadSnapshot()
	if err != nil {
		return err
	}
	positions := make([]model.ValvePosition, 0, len(snap.Valves))
	for _, pos := range snap.Valves {
		positions = append(positions, pos)
	}
	s.Valves.RestoreValvePositions(positions)
	for _, tankID := range []string{model.TankIDMain, model.TankIDNew, model.TankIDOld} {
		baseline, err := s.Store.LoadBaseline(tankID)
		if err != nil {
			continue
		}
		offset, _ := s.Store.LoadOffset(tankID)
		_ = s.Level.RestoreBaseline(tankID, baseline, offset)
		if tankID == model.TankIDMain {
			s.LevelState.Set(baseline + offset)
		}
	}
	for _, tankID := range []string{model.TankIDMain, model.TankIDNew, model.TankIDOld} {
		if gauge, err := s.Store.LoadGauge(tankID); err == nil {
			_ = s.Level.RestoreGauge(gauge)
		}
	}
	if snap.HeaderSetpoint != 0 {
		_ = s.Header.WriteSetpoint(snap.HeaderSetpoint)
	}
	return nil
}
