package localtools

import (
	"context"
	"log/slog"
	"time"
)

// Deps holds callbacks injected at wiring time (main.go), avoiding import cycles.
type Deps struct {
	GetSetting   func(key string) (string, error)
	LoadBaseline func() (Baseline, error)
	SaveBaseline func(Baseline) error
}

// OnROI is called after each collection cycle with the per-window delta.
type OnROI func(roi WindowROI)

// Agent runs background polling for local tool ROI metrics.
// Optional: silently exits if neither RTK nor Headroom is available/enabled.
type Agent struct {
	deps     Deps
	onROI    OnROI
	interval time.Duration
	logger   *slog.Logger
}

const (
	settingRTKEnabled      = "localtools.rtk.enabled"
	settingHeadroomEnabled = "localtools.headroom.enabled"
	reprobeInterval        = 10 * time.Minute
)

// NewAgent creates a localtools Agent. Call Run in a separate goroutine.
func NewAgent(deps Deps, interval time.Duration, onROI OnROI, logger *slog.Logger) *Agent {
	if logger == nil {
		logger = slog.Default()
	}
	return &Agent{deps: deps, onROI: onROI, interval: interval, logger: logger}
}

// Run starts the polling loop. Implements agent.AgentRunner.
// Returns nil when ctx is cancelled normally.
func (a *Agent) Run(ctx context.Context) error {
	avail := a.probeFiltered(ctx)
	if !avail.RTK && !avail.Headroom {
		a.logger.Debug("localtools: no tools available or enabled — ROI collection skipped")
		return nil
	}

	baseline, err := a.deps.LoadBaseline()
	if err != nil {
		a.logger.Warn("localtools: load baseline failed", "err", err)
	}

	collector := New(avail, baseline, a.logger)

	a.logger.Info("localtools: ROI collection started",
		"rtk", avail.RTK, "headroom", avail.Headroom,
	)

	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()
	reprobeAt := time.Now().Add(reprobeInterval)

	persist := func() {
		if err := a.deps.SaveBaseline(collector.Baseline()); err != nil {
			a.logger.Warn("localtools: save baseline failed", "err", err)
		}
	}

	for {
		select {
		case <-ctx.Done():
			persist()
			return nil
		case <-ticker.C:
			if time.Now().After(reprobeAt) {
				collector.SetAvailability(a.probeFiltered(ctx))
				reprobeAt = time.Now().Add(reprobeInterval)
			}
			roi := collector.Collect(ctx)
			if a.onROI != nil {
				a.onROI(roi)
			}
			a.logger.Debug("localtools: poll",
				"rtk_saved", roi.SavedTokensRTK,
				"hd_saved", roi.SavedTokensHeadroom,
				"compression_pct", roi.CompressionRatio*100,
				"usd_saved", roi.SavingsUSDHeadroom,
			)
			persist()
		}
	}
}

func (a *Agent) probeFiltered(ctx context.Context) Availability {
	av := Probe(ctx)
	if av.RTK {
		if v, _ := a.deps.GetSetting(settingRTKEnabled); v == "false" {
			av.RTK = false
		}
	}
	if av.Headroom {
		if v, _ := a.deps.GetSetting(settingHeadroomEnabled); v == "false" {
			av.Headroom = false
		}
	}
	return av
}
