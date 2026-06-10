package localtools

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

const headroomPollTimeout = 5 * time.Second

var pollClient = &http.Client{Timeout: headroomPollTimeout}

// pollHeadroom fetches GET /stats from the local Headroom proxy.
// Returns nil without error when the daemon is offline — caller treats as zero delta.
func pollHeadroom(ctx context.Context) *HeadroomStats {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, headroomStatsURL, nil)
	if err != nil {
		return nil
	}

	resp, err := pollClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil
	}

	var s HeadroomStats
	if json.Unmarshal(body, &s) != nil {
		return nil
	}
	return &s
}
