package sg

import (
	"fmt"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// NotOpenToWorldID is the check's unique, stable ID. Never reuse or renumber it.
const NotOpenToWorldID = "OUTSCALE_SG_001"

// openToWorld reports whether the rule lets the whole Internet reach something
// other than HTTP(S). ICMP is ignored, 80/443 are the only public ports allowed.
func openToWorld(r Rule) bool {
	world := false
	for _, ip := range r.IPRanges {
		if ip == "0.0.0.0/0" {
			world = true
		}
	}
	if !world || r.Protocol == "icmp" {
		return false
	}
	if r.Protocol == "tcp" && r.From == r.To && (r.From == 80 || r.From == 443) {
		return false
	}
	return true
}

// checkIfNotOpenToWorld (≈ AWS "RDS have properly restricted security groups",
// YAMAS NET_005 / NET_004): no Security Group accepts 0.0.0.0/0 except on 80/443.
// Outscale has no managed database, so the rule applies to every Security Group.
func checkIfNotOpenToWorld(groups internal.Fetched[SecurityGroup]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Security Groups are not open to the world", "Check that no Security Group accepts 0.0.0.0/0 on a port other than 80 or 443", id)
		internal.Evaluate(cfg, check, groups, "Security Groups", func(g SecurityGroup) *internal.Verdict {
			for _, r := range g.Rules {
				if openToWorld(r) {
					return internal.No(g.ID, fmt.Sprintf("Security Group %s (%s) accepts 0.0.0.0/0 on %s ports %d-%d", g.ID, g.Name, r.Protocol, r.From, r.To))
				}
			}
			return internal.Yes(g.ID, "Security Group "+g.ID+" ("+g.Name+") is not open to the world")
		})
	}
}
