package lbu

import (
	"fmt"
	"strings"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// HTTPSOnlyID is the check's unique, stable ID. Never reuse or renumber it.
const HTTPSOnlyID = "OUTSCALE_LBU_001"

// checkIfHTTPSOnly (≈ AWS "Cloudfronts only allow HTTPS or redirect to HTTPS",
// YAMAS DATA_017): every listener of an internet-facing load balancer is
// encrypted (HTTPS or SSL). OAPI exposes no HTTP->HTTPS redirect, so a plain
// HTTP/TCP listener is reported even if the application redirects.
func checkIfHTTPSOnly(lbs internal.Fetched[LoadBalancer]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Internet-facing load balancers only listen on HTTPS", "Check that every listener of an internet-facing load balancer uses HTTPS or SSL", id)
		internal.Evaluate(cfg, check, lbs, "load balancers", func(lb LoadBalancer) *internal.Verdict {
			if lb.Type != "internet-facing" {
				return nil
			}
			for _, l := range lb.Listeners {
				if p := strings.ToUpper(l.Protocol); p != "HTTPS" && p != "SSL" {
					return internal.No(lb.Name, fmt.Sprintf("Load balancer %s has a clear-text %s listener on port %d", lb.Name, l.Protocol, l.Port))
				}
			}
			return internal.Yes(lb.Name, "Load balancer "+lb.Name+" only has encrypted listeners")
		})
	}
}
