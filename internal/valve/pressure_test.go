package valve

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/store"
)

func TestHeaderSetpointWriteRead(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	header := NewHeader(st, event.NewBus())
	if err := header.WriteSetpoint(320); err != nil {
		t.Fatal(err)
	}
	if got := header.ReadSetpoint(); got != 320 {
		t.Fatalf("expected 320, got %v", got)
	}
}

func TestHeaderReloadFromStore(t *testing.T) {
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first := NewHeader(st, event.NewBus())
	if err := first.WriteSetpoint(275); err != nil {
		t.Fatal(err)
	}
	second := NewHeader(st, event.NewBus())
	if got := second.ReadSetpoint(); got != 275 {
		t.Fatalf("expected reloaded 275, got %v", got)
	}
}
