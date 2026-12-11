package net

import (
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfNetCIDRLargeEnough(t *testing.T) {
	for cidr, want := range map[string]string{"10.0.0.0/16": "OK", "10.0.0.0/20": "OK", "10.0.0.0/24": "FAIL", "garbage": "FAIL"} {
		in := internal.Fetched[Net]{Items: []Net{{ID: "vpc-1", IPRange: cidr}}}
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfNetCIDRLargeEnough(in)(cfg, CIDRSizeID) })
		if check.Status != want {
			t.Errorf("%s: status = %s, want %s", cidr, check.Status, want)
		}
	}
}
