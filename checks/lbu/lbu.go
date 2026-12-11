package lbu

import (
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	list, err := GetLoadBalancers(s)
	lbs := internal.Fetch("load balancers", list, err)

	internal.RunCategory("LBU", c, queue,
		internal.Entry{ID: HTTPSOnlyID, Run: checkIfHTTPSOnly(lbs)},
		internal.Entry{ID: AccessLogsID, Run: checkIfAccessLogsEnabled(lbs)},
	)
}
