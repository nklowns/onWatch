package localtools

import (
	"context"
	"log/slog"
	"sync"
)

// Collector fans out RTK and Headroom polls concurrently and computes per-window deltas.
// It is safe for concurrent use; the main agent calls Collect once per poll tick.
type Collector struct {
	mu       sync.Mutex
	baseline Baseline
	avail    Availability
	logger   *slog.Logger
}

// New creates a Collector. Call Probe separately and pass the result to SetAvailability.
func New(avail Availability, baseline Baseline, logger *slog.Logger) *Collector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{avail: avail, baseline: baseline, logger: logger}
}

// SetAvailability updates the tool availability state (e.g. after a re-probe).
func (c *Collector) SetAvailability(av Availability) {
	c.mu.Lock()
	c.avail = av
	c.mu.Unlock()
}

// Collect runs both pollers concurrently and returns the per-window ROI delta.
// Returns a zero WindowROI if both tools are unavailable or offline.
func (c *Collector) Collect(ctx context.Context) WindowROI {
	c.mu.Lock()
	avail := c.avail
	c.mu.Unlock()

	if !avail.RTK && !avail.Headroom {
		return WindowROI{}
	}

	type rtkOut struct{ r *RTKReport }
	type hdOut struct{ s *HeadroomStats }

	rtkCh := make(chan rtkOut, 1)
	hdCh := make(chan hdOut, 1)

	if avail.RTK {
		go func() { rtkCh <- rtkOut{pollRTK(ctx)} }()
	} else {
		rtkCh <- rtkOut{}
	}

	if avail.Headroom {
		go func() { hdCh <- hdOut{pollHeadroom(ctx)} }()
	} else {
		hdCh <- hdOut{}
	}

	rtk := <-rtkCh
	hd := <-hdCh

	c.mu.Lock()
	defer c.mu.Unlock()
	return c.computeDelta(rtk.r, hd.s)
}

// Baseline returns a copy of the current baseline for persistence.
func (c *Collector) Baseline() Baseline {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.baseline
}

func (c *Collector) computeDelta(rtk *RTKReport, hd *HeadroomStats) WindowROI {
	roi := WindowROI{}

	if rtk != nil {
		if d := rtk.Summary.TotalSaved - c.baseline.RTKTotalSaved; d > 0 {
			roi.SavedTokensRTK = d
		}
		c.baseline.RTKTotalSaved = rtk.Summary.TotalSaved
	}

	if hd != nil {
		life := hd.PersistentSavings.Lifetime
		if d := life.TokensSaved - c.baseline.HDTokensSaved; d > 0 {
			roi.SavedTokensHeadroom = d
		}
		if d := life.CompressionSavingsUSD - c.baseline.HDSavingsUSD; d > 0 {
			roi.SavingsUSDHeadroom = d
		}
		roi.CompressionRatio = hd.Tokens.AllLayersSavingsPct / 100.0
		c.baseline.HDTokensSaved = life.TokensSaved
		c.baseline.HDSavingsUSD = life.CompressionSavingsUSD
	}

	return roi
}
