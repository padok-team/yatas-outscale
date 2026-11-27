package net

import (
	"fmt"
	"strings"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// Check IDs (OUTSCALE_<CATEGORY>_<NNN>). Users reference them in `.yatas.yml`:
// never reuse or renumber them.
const (
	SingleNetID        = "OUTSCALE_NET_001"
	PublicAndPrivateID = "OUTSCALE_NET_002"
	TwoSubnetsID       = "OUTSCALE_NET_003"
	SubregionsID       = "OUTSCALE_NET_004"
)

func subnetsByNet(subnets []Subnet) map[string][]Subnet {
	m := map[string][]Subnet{}
	for _, s := range subnets {
		m[s.NetID] = append(m[s.NetID], s)
	}
	return m
}

// checkIfSingleNet (≈ AWS "VPC can't be in the same account"): the account holds
// at most one Net, so environments are separated by account, not by Net.
// It is NOT tagged HDS: it is only a rough proxy for YAMAS SEC_009 (prod and
// non-prod separated), and an account legitimately holding several Nets would
// fail it.
func checkIfSingleNet(nets internal.Fetched[Net]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("Nets can't be in the same account", "Check that the account has a single Net", id)
		internal.Evaluate(cfg, check, nets, "Nets", func(n Net) *internal.Verdict {
			if len(nets.Items) > 1 {
				return internal.No(n.ID, fmt.Sprintf("Net %s shares its account with %d other Net(s)", n.ID, len(nets.Items)-1))
			}
			return internal.Yes(n.ID, "Net "+n.ID+" is the only Net of the account")
		})
	}
}

// checkIfAtLeastTwoSubnets (≈ AWS "VPC have at least 2 subnets").
func checkIfAtLeastTwoSubnets(nets internal.Fetched[Net], subnets internal.Fetched[Subnet]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Nets have at least 2 subnets", "Check that every Net has at least 2 subnets", id)
		if subnets.Failed(&check, "subnets") {
			cfg.Queue <- check
			return
		}
		by := subnetsByNet(subnets.Items)
		internal.Evaluate(cfg, check, nets, "Nets", func(n Net) *internal.Verdict {
			if c := len(by[n.ID]); c < 2 {
				return internal.No(n.ID, fmt.Sprintf("Net %s has %d subnet(s), at least 2 are expected", n.ID, c))
			}
			return internal.Yes(n.ID, "Net "+n.ID+" has at least 2 subnets")
		})
	}
}

// checkIfSubnetsInDifferentSubregions (≈ AWS "VPC's Subnets are in different
// zones"): a Net with several subnets spreads them over several Subregions.
// Nets with fewer than 2 subnets are left to OUTSCALE_NET_003.
func checkIfSubnetsInDifferentSubregions(nets internal.Fetched[Net], subnets internal.Fetched[Subnet]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Net subnets are in different Subregions", "Check that the subnets of every Net span at least 2 Subregions", id)
		if subnets.Failed(&check, "subnets") {
			cfg.Queue <- check
			return
		}
		by := subnetsByNet(subnets.Items)
		internal.Evaluate(cfg, check, nets, "Nets", func(n Net) *internal.Verdict {
			zones := map[string]bool{}
			for _, s := range by[n.ID] {
				zones[s.Subregion] = true
			}
			if len(by[n.ID]) < 2 {
				return nil
			}
			if len(zones) < 2 {
				return internal.No(n.ID, "All the subnets of Net "+n.ID+" are in a single Subregion")
			}
			return internal.Yes(n.ID, fmt.Sprintf("Subnets of Net %s span %d Subregions", n.ID, len(zones)))
		})
	}
}

// isPublic: a subnet is public when its route table (the one linked to it, else
// the Net's main one) routes to an Internet Service ("igw-...").
func isPublic(s Subnet, tables []RouteTable) bool {
	var main *RouteTable
	for i, t := range tables {
		if t.NetID != s.NetID {
			continue
		}
		for _, linked := range t.SubnetIDs {
			if linked == s.ID {
				return hasInternetRoute(t)
			}
		}
		if t.Main {
			main = &tables[i]
		}
	}
	return main != nil && hasInternetRoute(*main)
}

func hasInternetRoute(t RouteTable) bool {
	for _, g := range t.GatewayIDs {
		if strings.HasPrefix(g, "igw-") {
			return true
		}
	}
	return false
}

// checkIfPublicAndPrivateSubnets (≈ AWS "VPCs have private and public subnets").
func checkIfPublicAndPrivateSubnets(nets internal.Fetched[Net], subnets internal.Fetched[Subnet], tables internal.Fetched[RouteTable]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("Nets have private and public subnets", "Check that every Net has at least one public and one private subnet", id)
		if subnets.Failed(&check, "subnets") || tables.Failed(&check, "route tables") {
			cfg.Queue <- check
			return
		}
		by := subnetsByNet(subnets.Items)
		internal.Evaluate(cfg, check, nets, "Nets", func(n Net) *internal.Verdict {
			var public, private int
			for _, s := range by[n.ID] {
				if isPublic(s, tables.Items) {
					public++
				} else {
					private++
				}
			}
			switch {
			case public == 0:
				return internal.No(n.ID, "Net "+n.ID+" has no public subnet")
			case private == 0:
				return internal.No(n.ID, "Net "+n.ID+" has no private subnet")
			default:
				return internal.Yes(n.ID, "Net "+n.ID+" has at least one public and one private subnet")
			}
		})
	}
}
