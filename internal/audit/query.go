package audit

import (
	"tankfarm/internal/model"
)

func (a *Auditor) Recent(kind string, limit int) ([]model.AuditEntry, error) {
	entries, err := a.store.LoadAudits()
	if err != nil {
		return nil, err
	}
	if kind != "" {
		filtered := make([]model.AuditEntry, 0)
		for _, entry := range entries {
			if entry.Kind == kind {
				filtered = append(filtered, entry)
			}
		}
		entries = filtered
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}
