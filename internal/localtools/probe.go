package localtools

import (
	"context"
	"net/http"
	"os/exec"
	"time"
)

const headroomStatsURL = "http://localhost:8787/stats"

var probeClient = &http.Client{Timeout: 3 * time.Second}

// Probe checks whether RTK and Headroom are available on this system.
// Results are advisory — callers must tolerate either being absent at any later poll.
func Probe(ctx context.Context) Availability {
	av := Availability{ProbeAt: time.Now()}

	// RTK: presence check only — no need to call it
	_, err := exec.LookPath("rtk")
	av.RTK = err == nil

	// Headroom: live HTTP check
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, headroomStatsURL, nil)
	if err == nil {
		resp, err := probeClient.Do(req)
		if err == nil {
			resp.Body.Close()
			av.Headroom = resp.StatusCode == http.StatusOK
		}
	}

	return av
}
