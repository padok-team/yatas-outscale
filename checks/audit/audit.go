package audit

import (
	"sync"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// lookback is the window searched for API logs.
const lookback = 7 * 24 * time.Hour

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	last, err := LastAPILogs(s, time.Now().Add(-lookback))
	logs := internal.Fetch("API logs", []time.Time{last}, err)

	internal.RunCategory("AUDIT", c, queue,
		internal.Entry{ID: APILogsID, Run: checkIfAPILogsActive(logs)},
	)
}
