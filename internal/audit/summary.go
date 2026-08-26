package audit

import "tankfarm/internal/model"

type Summary struct {
	Total  int
	ByKind map[string]int
	ByTank map[string]int
	Latest *model.AuditEntry
}

func (a *Auditor) Summarize() (Summary, error) {
	entries, err := a.store.LoadAudits()
	if err != nil {
		return Summary{}, err
	}
	summary := Summary{
		ByKind: make(map[string]int),
		ByTank: make(map[string]int),
	}
	for _, entry := range entries {
		summary.Total++
		summary.ByKind[entry.Kind]++
		summary.ByTank[entry.TankID]++
		if summary.Latest == nil || entry.At > summary.Latest.At {
			copyEntry := entry
			summary.Latest = &copyEntry
		}
	}
	return summary, nil
}
