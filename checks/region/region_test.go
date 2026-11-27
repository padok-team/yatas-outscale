package region

import (
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfRegionAllowed(t *testing.T) {
	for region, want := range map[string]string{"eu-west-2": "OK", "cloudgouv-eu-west-1": "OK", "us-east-2": "FAIL", "": "FAIL"} {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfRegionAllowed(region)(cfg, RegionAllowedID) })
		if check.Status != want {
			t.Errorf("%q: status = %s, want %s", region, check.Status, want)
		}
	}
}
