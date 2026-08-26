package store

func ValveKey(id string) string {
	return "valve/" + id
}

func BaselineKey(tankID string) string {
	return "baseline/" + tankID
}

func OffsetKey(tankID string) string {
	return "offset/" + tankID
}

func GaugeKey(tankID string) string {
	return "gauge/" + tankID
}

func HeaderKey() string {
	return "header/setpoint"
}

func EsdLatchKey(tankID string) string {
	return "esd/latch/" + tankID
}

func AuditPrefix() string {
	return "audit/"
}

func AuditKey(id string) string {
	return "audit/" + id
}

func SnapshotKey() string {
	return "snapshot"
}
