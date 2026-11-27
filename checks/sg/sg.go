package sg

import (
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	list, err := GetSecurityGroups(s)
	groups := internal.Fetch("Security Groups", list, err)

	internal.RunCategory("SG", c, queue,
		internal.Entry{ID: NotOpenToWorldID, Run: checkIfNotOpenToWorld(groups)},
	)
}
