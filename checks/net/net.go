package net

import (
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	netList, err := GetNets(s)
	nets := internal.Fetch("Nets", netList, err)
	subList, err := GetSubnets(s)
	subnets := internal.Fetch("subnets", subList, err)
	rtList, err := GetRouteTables(s)
	tables := internal.Fetch("route tables", rtList, err)

	internal.RunCategory("NET", c, queue,
		internal.Entry{ID: SingleNetID, Run: checkIfSingleNet(nets)},
		internal.Entry{ID: PublicAndPrivateID, Run: checkIfPublicAndPrivateSubnets(nets, subnets, tables)},
		internal.Entry{ID: TwoSubnetsID, Run: checkIfAtLeastTwoSubnets(nets, subnets)},
		internal.Entry{ID: SubregionsID, Run: checkIfSubnetsInDifferentSubregions(nets, subnets)},
		internal.Entry{ID: CIDRSizeID, Run: checkIfNetCIDRLargeEnough(nets)},
	)
}
