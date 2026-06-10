package localtools

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"
)

const rtkTimeout = 10 * time.Second

// pollRTK runs `rtk gain --all --format json` and returns the parsed report.
// Returns nil without error when rtk is absent or times out — caller treats as zero delta.
func pollRTK(ctx context.Context) *RTKReport {
	ctx, cancel := context.WithTimeout(ctx, rtkTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "rtk", "gain", "--all", "--format", "json").Output()
	if err != nil {
		return nil
	}

	var r RTKReport
	if json.Unmarshal(out, &r) != nil {
		return nil
	}
	return &r
}
