package localtools_test

import (
	"testing"

	"github.com/onllm-dev/onwatch/v2/internal/store"
)

func TestLocaltoolsBaseline_RoundTrip(t *testing.T) {
	db, err := store.New(":memory:")
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}

	// Initial load should return zero-value (rows seeded by migration)
	b, err := db.GetLocaltoolsBaseline()
	if err != nil {
		t.Fatalf("GetLocaltoolsBaseline initial: %v", err)
	}
	if b.RTKSaved != 0 || b.HDTokens != 0 {
		t.Fatalf("expected zero baseline, got %+v", b)
	}

	// Save a non-zero baseline
	want := store.LocaltoolsBaseline{RTKSaved: 1234, HDTokens: 5678, HDSavingsUSD: 0.99}
	if err := db.SaveLocaltoolsBaseline(want); err != nil {
		t.Fatalf("SaveLocaltoolsBaseline: %v", err)
	}

	// Reload and compare
	got, err := db.GetLocaltoolsBaseline()
	if err != nil {
		t.Fatalf("GetLocaltoolsBaseline after save: %v", err)
	}
	if got.RTKSaved != want.RTKSaved || got.HDTokens != want.HDTokens || got.HDSavingsUSD != want.HDSavingsUSD {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, want)
	}
}
