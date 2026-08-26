package store

import (
	"errors"
	"testing"

	"tankfarm/internal/model"
)

func TestStoreValvePositionRoundTrip(t *testing.T) {
	st, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pos := model.ValvePosition{ID: "v1", Name: "esd", Position: model.PositionClosed, Persisted: true}
	if err := st.PersistValvePosition(pos); err != nil {
		t.Fatal(err)
	}
	got, err := st.LoadValvePosition("v1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Position != pos.Position || got.ID != pos.ID {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestStoreMissingKey(t *testing.T) {
	st, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.LoadValvePosition("missing"); !errors.Is(err, model.ErrStoreNotFound) {
		t.Fatalf("expected ErrStoreNotFound, got %v", err)
	}
}

func TestStoreSnapshotRoundTrip(t *testing.T) {
	st, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	snap := EmptySnapshot()
	snap.Offsets["tank-main"] = 250
	snap.HeaderSetpoint = 310
	if err := st.SaveSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	got, err := st.ReadSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if got.Offsets["tank-main"] != 250 || got.HeaderSetpoint != 310 {
		t.Fatalf("snapshot mismatch: %+v", got)
	}
}
