package model

type Tank struct {
	ID       string
	Name     string
	Capacity float64
}

func NewTank(id string, name string, capacity float64) Tank {
	return Tank{ID: id, Name: name, Capacity: capacity}
}

type ValvePosition struct {
	ID        string
	Name      string
	Position  string
	Persisted bool
	UpdatedAt int64
}

type PumpState struct {
	ID       string
	Name     string
	Running  bool
	Setpoint float64
	HeaderID string
}

type LevelState struct {
	TankID      string
	GaugeID     string
	Reading     float64
	Baseline    float64
	Offset      float64
	Confirmed   bool
	ConfirmSeq  int64
	AcceptedSeq int64
}

type GaugeState struct {
	TankID      string
	GaugeID     string
	Confirmed   bool
	ConfirmSeq  int64
	AcceptedSeq int64
}

type InertState struct {
	TankID    string
	Pressure  float64
	Alarm     bool
	Confirmed bool
}

type EsdState struct {
	TankID     string
	Latched    bool
	TestActive bool
	TripCount  int
}

type AuditEntry struct {
	ID      string
	Kind    string
	TankID  string
	Message string
	At      int64
}

const (
	PositionOpen   = "open"
	PositionClosed = "closed"
	HighLimitMM    = 9200.0
	InertLowKPa    = 80.0
	InertHighKPa   = 120.0
)

const (
	PumpIDTransferA = "pump-a"
	PumpIDTransferB = "pump-b"
	ValveIDInlet    = "valve-inlet"
	ValveIDOutlet   = "valve-outlet"
	ValveIDEsd      = "valve-esd"
	ValveIDVent     = "valve-vent"
	ValveIDNewTank  = "valve-tank-new"
	ValveIDOldTank  = "valve-tank-old"
	TankIDNew       = "tank-new"
	TankIDOld       = "tank-old"
	TankIDMain      = "tank-main"
)
