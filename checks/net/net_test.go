package net

import (
	"errors"
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func fetched[T any](items ...T) internal.Fetched[T] { return internal.Fetched[T]{Items: items} }

func assertStatus(t *testing.T, name string, run func(commons.CheckConfig), want string) {
	t.Helper()
	check := internal.RunCheck(run)
	if check.Status != want {
		t.Errorf("%s: status = %s, want %s (%+v)", name, check.Status, want, check.Results)
	}
	if hds := check.Categories[len(check.Categories)-1] == "HDS"; hds == (check.Name == "Nets can't be in the same account") {
		t.Errorf("%s: unexpected HDS tag state: %v", name, check.Categories)
	}
}

func Test_checkIfSingleNet(t *testing.T) {
	assertStatus(t, "one", func(c commons.CheckConfig) { checkIfSingleNet(fetched(Net{ID: "n1"}))(c, SingleNetID) }, "OK")
	assertStatus(t, "two", func(c commons.CheckConfig) { checkIfSingleNet(fetched(Net{ID: "n1"}, Net{ID: "n2"}))(c, SingleNetID) }, "FAIL")
	assertStatus(t, "error", func(c commons.CheckConfig) {
		checkIfSingleNet(internal.Fetched[Net]{Err: errors.New("401")})(c, SingleNetID)
	}, "FAIL")
}

func Test_checkIfAtLeastTwoSubnets(t *testing.T) {
	nets := fetched(Net{ID: "n1"})
	assertStatus(t, "two", func(c commons.CheckConfig) {
		checkIfAtLeastTwoSubnets(nets, fetched(Subnet{"s1", "n1", "a"}, Subnet{"s2", "n1", "a"}))(c, TwoSubnetsID)
	}, "OK")
	assertStatus(t, "one", func(c commons.CheckConfig) {
		checkIfAtLeastTwoSubnets(nets, fetched(Subnet{"s1", "n1", "a"}))(c, TwoSubnetsID)
	}, "FAIL")
	assertStatus(t, "error", func(c commons.CheckConfig) {
		checkIfAtLeastTwoSubnets(nets, internal.Fetched[Subnet]{Err: errors.New("401")})(c, TwoSubnetsID)
	}, "FAIL")
}

func Test_checkIfSubnetsInDifferentSubregions(t *testing.T) {
	nets := fetched(Net{ID: "n1"})
	assertStatus(t, "different", func(c commons.CheckConfig) {
		checkIfSubnetsInDifferentSubregions(nets, fetched(Subnet{"s1", "n1", "a"}, Subnet{"s2", "n1", "b"}))(c, SubregionsID)
	}, "OK")
	assertStatus(t, "same", func(c commons.CheckConfig) {
		checkIfSubnetsInDifferentSubregions(nets, fetched(Subnet{"s1", "n1", "a"}, Subnet{"s2", "n1", "a"}))(c, SubregionsID)
	}, "FAIL")
	assertStatus(t, "error", func(c commons.CheckConfig) {
		checkIfSubnetsInDifferentSubregions(nets, internal.Fetched[Subnet]{Err: errors.New("401")})(c, SubregionsID)
	}, "FAIL")
}

func Test_checkIfPublicAndPrivateSubnets(t *testing.T) {
	nets := fetched(Net{ID: "n1"})
	subs := fetched(Subnet{"pub", "n1", "a"}, Subnet{"priv", "n1", "b"})
	main := RouteTable{ID: "rtb-main", NetID: "n1", Main: true, GatewayIDs: []string{"vgw-1"}}
	pubTable := RouteTable{ID: "rtb-pub", NetID: "n1", SubnetIDs: []string{"pub"}, GatewayIDs: []string{"igw-1"}}

	assertStatus(t, "public + private (main table)", func(c commons.CheckConfig) {
		checkIfPublicAndPrivateSubnets(nets, subs, fetched(main, pubTable))(c, PublicAndPrivateID)
	}, "OK")
	assertStatus(t, "no public", func(c commons.CheckConfig) {
		checkIfPublicAndPrivateSubnets(nets, subs, fetched(main))(c, PublicAndPrivateID)
	}, "FAIL")
	publicMain := RouteTable{ID: "rtb-main", NetID: "n1", Main: true, GatewayIDs: []string{"igw-1"}}
	assertStatus(t, "no private (main table is public)", func(c commons.CheckConfig) {
		checkIfPublicAndPrivateSubnets(nets, subs, fetched(publicMain))(c, PublicAndPrivateID)
	}, "FAIL")
	assertStatus(t, "route tables error", func(c commons.CheckConfig) {
		checkIfPublicAndPrivateSubnets(nets, subs, internal.Fetched[RouteTable]{Err: errors.New("401")})(c, PublicAndPrivateID)
	}, "FAIL")
}
