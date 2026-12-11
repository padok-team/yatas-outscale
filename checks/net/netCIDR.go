package net

import (
	stdnet "net"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// CIDRSizeID is the check's unique, stable ID. Never reuse or renumber it.
const CIDRSizeID = "OUTSCALE_NET_005"

// checkIfNetCIDRLargeEnough (≈ AWS "VPC CIDRs are bigger than /20").
func checkIfNetCIDRLargeEnough(nets internal.Fetched[Net]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("Net CIDRs are /20 or bigger", "Check that every Net has an IP range of /20 or bigger", id)
		internal.Evaluate(cfg, check, nets, "Nets", func(n Net) *internal.Verdict {
			_, block, err := stdnet.ParseCIDR(n.IPRange)
			if err != nil {
				return internal.No(n.ID, "Unable to evaluate: Net "+n.ID+" has an unreadable IP range "+n.IPRange)
			}
			if ones, _ := block.Mask.Size(); ones > 20 {
				return internal.No(n.ID, "Net "+n.ID+" range "+n.IPRange+" is smaller than /20")
			}
			return internal.Yes(n.ID, "Net "+n.ID+" range "+n.IPRange+" is /20 or bigger")
		})
	}
}
