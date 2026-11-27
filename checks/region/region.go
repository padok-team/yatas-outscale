package region

import (
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// RegionAllowedID is the check's unique, stable ID. Never reuse or renumber it.
const RegionAllowedID = "OUTSCALE_REGION_001"

// allowed are the Outscale regions located in the EU: eu-west-2 (Paris) and
// cloudgouv-eu-west-1 (SecNumCloud). PHI must stay in one of them.
var allowed = map[string]bool{"eu-west-2": true, "cloudgouv-eu-west-1": true}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	internal.RunCategory("REGION", c, queue,
		internal.Entry{ID: RegionAllowedID, Run: checkIfRegionAllowed(s.Target.Region)},
	)
}

// checkIfRegionAllowed (YAMAS DATA_001 "PHI data must stay in chosen Cloud
// Provider regions"): the audited account is in an EU region. An Outscale
// account/API endpoint is bound to one region, so the target's region is the
// region where its resources live.
func checkIfRegionAllowed(region string) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Resources are hosted in an EU region", "Check that the audited region is eu-west-2 or cloudgouv-eu-west-1", id)
		if allowed[region] {
			internal.Pass(&check, region, "Region "+region+" is an EU region")
		} else {
			internal.Fail(&check, region, "Region "+region+" is not an allowed EU region")
		}
		cfg.Queue <- check
	}
}
