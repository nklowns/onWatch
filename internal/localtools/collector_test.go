package localtools

import (
	"context"
	"testing"
)

func TestComputeDelta_RTK(t *testing.T) {
	c := &Collector{baseline: Baseline{RTKTotalSaved: 1000}}
	roi := c.computeDelta(&RTKReport{Summary: RTKSummary{TotalSaved: 1500}}, nil)
	if roi.SavedTokensRTK != 500 {
		t.Fatalf("want 500 rtk delta, got %d", roi.SavedTokensRTK)
	}
	if c.baseline.RTKTotalSaved != 1500 {
		t.Fatalf("want baseline updated to 1500, got %d", c.baseline.RTKTotalSaved)
	}
}

func TestComputeDelta_NegativeDeltaIgnored(t *testing.T) {
	c := &Collector{baseline: Baseline{RTKTotalSaved: 2000}}
	roi := c.computeDelta(&RTKReport{Summary: RTKSummary{TotalSaved: 1500}}, nil)
	if roi.SavedTokensRTK != 0 {
		t.Fatalf("negative delta must be zero, got %d", roi.SavedTokensRTK)
	}
}

func TestComputeDelta_Headroom(t *testing.T) {
	c := &Collector{baseline: Baseline{HDTokensSaved: 100, HDSavingsUSD: 0.01}}
	stats := &HeadroomStats{
		Tokens: HeadroomTokens{AllLayersSavingsPct: 30.0},
		PersistentSavings: HeadroomPersistentSavings{
			Lifetime: HeadroomLifetime{TokensSaved: 600, CompressionSavingsUSD: 0.05},
		},
	}
	roi := c.computeDelta(nil, stats)
	if roi.SavedTokensHeadroom != 500 {
		t.Fatalf("want 500 hd delta, got %d", roi.SavedTokensHeadroom)
	}
	if roi.CompressionRatio != 0.30 {
		t.Fatalf("want 0.30 ratio, got %f", roi.CompressionRatio)
	}
}

func TestComputeDelta_BothNil(t *testing.T) {
	c := &Collector{}
	roi := c.computeDelta(nil, nil)
	if roi != (WindowROI{}) {
		t.Fatalf("all-nil inputs should produce zero ROI")
	}
}

func TestCollect_NeitherAvailable(t *testing.T) {
	c := New(Availability{RTK: false, Headroom: false}, Baseline{}, nil)
	roi := c.Collect(context.Background())
	if roi != (WindowROI{}) {
		t.Fatalf("expect zero ROI when nothing available")
	}
}
