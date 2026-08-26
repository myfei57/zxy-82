package audit

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/store"
)

func TestAuditRecordAndSummarize(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bus := event.NewBus()
	auditor := NewAuditor(st, bus)
	if err := auditor.Record("pump.started", "pump-a", "pump started"); err != nil {
		t.Fatal(err)
	}
	if err := auditor.Record("esd.closed", "tank-main", "trip"); err != nil {
		t.Fatal(err)
	}
	summary, err := auditor.Summarize()
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 2 {
		t.Fatalf("expected 2 records, got %d", summary.Total)
	}
	recent, err := auditor.Recent("", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 1 {
		t.Fatalf("expected 1 recent record, got %d", len(recent))
	}
}
