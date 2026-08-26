package store

import (
	"sort"

	"tankfarm/internal/model"
)

func (s *Store) AppendAudit(entry model.AuditEntry) error {
	return s.Write(AuditKey(entry.ID), entry)
}

func (s *Store) LoadAudits() ([]model.AuditEntry, error) {
	keys, err := s.ListKeys(AuditPrefix())
	if err != nil {
		return nil, err
	}
	entries := make([]model.AuditEntry, 0, len(keys))
	for _, key := range keys {
		var entry model.AuditEntry
		if err := s.Read(key, &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i int, j int) bool {
		return entries[i].At > entries[j].At
	})
	return entries, nil
}
