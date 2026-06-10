// Package localtools provides optional ROI tracking for local AI token-saving tools.
// Integration is skipped silently when RTK or Headroom are not installed/running.
package localtools

import "time"

// RTKReport is the root output of `rtk gain --all --format json`.
type RTKReport struct {
	Summary RTKSummary `json:"summary"`
}

type RTKSummary struct {
	TotalCommands int     `json:"total_commands"`
	TotalInput    int     `json:"total_input"`
	TotalOutput   int     `json:"total_output"`
	TotalSaved    int     `json:"total_saved"`
	AvgSavingsPct float64 `json:"avg_savings_pct"`
}

// HeadroomStats is the relevant slice of GET /stats from the Headroom proxy.
type HeadroomStats struct {
	Tokens            HeadroomTokens           `json:"tokens"`
	PersistentSavings HeadroomPersistentSavings `json:"persistent_savings"`
}

type HeadroomTokens struct {
	Saved               int     `json:"saved"`
	ProxyCompSaved      int     `json:"proxy_compression_saved"`
	CLIFilteringSaved   int     `json:"cli_filtering_saved"`
	AllLayersSaved      int     `json:"all_layers_saved"`
	AllLayersSavingsPct float64 `json:"all_layers_savings_percent"`
}

type HeadroomPersistentSavings struct {
	Lifetime HeadroomLifetime `json:"lifetime"`
}

type HeadroomLifetime struct {
	TokensSaved           int     `json:"tokens_saved"`
	CompressionSavingsUSD float64 `json:"compression_savings_usd"`
}

// Availability holds the probed availability state of each tool.
type Availability struct {
	RTK      bool
	Headroom bool
	ProbeAt  time.Time
}

// Baseline holds cumulative values from the last poll (for delta computation).
type Baseline struct {
	RTKTotalSaved int
	HDTokensSaved int
	HDSavingsUSD  float64
}

// WindowROI is the per-poll-cycle delta ready for storage.
type WindowROI struct {
	SavedTokensRTK      int
	SavedTokensHeadroom int
	CompressionRatio    float64
	SavingsUSDHeadroom  float64
}
