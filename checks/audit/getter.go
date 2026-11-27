package audit

import (
	"time"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// LastAPILogs returns the most recent API log date inside the lookback window,
// or the zero time when there is none.
func LastAPILogs(s internal.Session, since time.Time) (time.Time, error) {
	if err := s.Valid(); err != nil {
		return time.Time{}, err
	}
	resp, _, err := s.Client.ApiLogApi.ReadApiLogs(s.Auth).ReadApiLogsRequest(osc.ReadApiLogsRequest{
		Filters:        &osc.FiltersApiLog{QueryDateAfter: osc.PtrString(since.UTC().Format("2006-01-02"))},
		ResultsPerPage: osc.PtrInt32(100),
	}).Execute()
	if err != nil {
		return time.Time{}, err
	}
	var last time.Time
	for _, l := range resp.GetLogs() {
		if t, err := time.Parse(time.RFC3339, l.GetQueryDate()); err == nil && t.After(last) {
			last = t
		}
	}
	return last, nil
}
