package vm

import (
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfNoPublicIP(t *testing.T) {
	for ip, want := range map[string]string{"": "OK", "203.0.113.10": "FAIL"} {
		in := internal.Fetched[VM]{Items: []VM{{ID: "i-1", State: "running", PublicIP: ip}}}
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfNoPublicIP(in)(cfg, NoPublicIPID) })
		if check.Status != want {
			t.Errorf("ip=%q: status = %s, want %s", ip, check.Status, want)
		}
	}
}
