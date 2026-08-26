package audit

import (
	"strconv"
	"time"

	"github.com/google/uuid"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
)

type Auditor struct {
	store *store.Store
	bus   *event.Bus
}

func NewAuditor(st *store.Store, b *event.Bus) *Auditor {
	a := &Auditor{store: st, bus: b}
	a.subscribe()
	return a
}

func (a *Auditor) subscribe() {
	topics := []string{
		model.EventValvePersisted,
		model.EventPumpStarted,
		model.EventPumpStopped,
		model.EventEsdClosed,
		model.EventEsdOpened,
		model.EventVentClosed,
		model.EventVentOpened,
		model.EventTankSwitched,
		model.EventInletOpened,
		model.EventInletReleased,
		model.EventLevelUpdated,
		model.EventGaugeSwitched,
		model.EventRecalibrated,
		model.EventLatchSet,
		model.EventLatchCleared,
		model.EventAlarmRaised,
		model.EventAlarmCleared,
		model.EventSetpointWritten,
	}
	for _, topic := range topics {
		a.bus.Subscribe(topic, a.recordEvent)
	}
}

func (a *Auditor) recordEvent(ev model.Event) {
	kind := ev.Type
	tankID := ""
	message := ev.Type
	switch payload := ev.Value.(type) {
	case model.ValveEvent:
		message = payload.ValveID + " " + payload.Position
	case model.PumpEvent:
		message = payload.PumpID + " running=" + boolText(payload.Running)
	case model.TankEvent:
		tankID = payload.NewTankID
		message = payload.NewTankID + " <- " + payload.OldTankID
	case model.InletEvent:
		tankID = payload.TankID
		message = payload.TankID + " open=" + boolText(payload.Open)
	case model.LevelEvent:
		tankID = payload.TankID
		message = payload.TankID + " reading=" + floatText(payload.Reading)
	case model.EsdEvent:
		tankID = payload.TankID
		message = payload.TankID + " latched=" + boolText(payload.Latched)
	case model.InertEvent:
		tankID = payload.TankID
		message = payload.TankID + " alarm=" + boolText(payload.Alarm)
	case model.HeaderEvent:
		message = "setpoint=" + floatText(payload.Setpoint)
	}
	_ = a.Record(kind, tankID, message)
}

func (a *Auditor) Record(kind string, tankID string, message string) error {
	entry := model.AuditEntry{
		ID:      uuid.NewString(),
		Kind:    kind,
		TankID:  tankID,
		Message: message,
		At:      time.Now().Unix(),
	}
	if err := a.store.AppendAudit(entry); err != nil {
		return err
	}
	a.bus.Publish(model.Event{
		Type:  model.EventAuditRecorded,
		At:    time.Now().Unix(),
		Value: entry,
	})
	return nil
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func floatText(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}
