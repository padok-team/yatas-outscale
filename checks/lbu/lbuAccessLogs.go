package lbu

import (
	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// AccessLogsID is the check's unique, stable ID. Never reuse or renumber it.
const AccessLogsID = "OUTSCALE_LBU_002"

// checkIfAccessLogsEnabled (≈ AWS "ELB have access logs enabled").
func checkIfAccessLogsEnabled(lbs internal.Fetched[LoadBalancer]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("Load balancers have access logs enabled", "Check that every load balancer publishes access logs", id)
		internal.Evaluate(cfg, check, lbs, "load balancers", func(lb LoadBalancer) *internal.Verdict {
			if lb.AccessLogs {
				return internal.Yes(lb.Name, "Load balancer "+lb.Name+" has access logs enabled")
			}
			return internal.No(lb.Name, "Load balancer "+lb.Name+" has access logs disabled")
		})
	}
}
