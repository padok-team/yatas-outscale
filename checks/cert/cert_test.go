package cert

import (
	"testing"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_certificateChecks(t *testing.T) {
	in := func(days int) internal.Fetched[Certificate] {
		return internal.Fetched[Certificate]{Items: []Certificate{{ID: "id-1", ORN: "orn-1", Name: "c", Expires: time.Now().AddDate(0, 0, days)}}}
	}
	used := func(ref string) internal.Fetched[string] { return internal.Fetched[string]{Items: []string{ref}} }
	cases := []struct {
		name string
		run  func(commons.CheckConfig, string)
		want string
	}{
		{"valid", checkIfValid(in(10)), "OK"},
		{"expired", checkIfValid(in(-1)), "FAIL"},
		{"long lived", checkIfExpiresLater(in(120)), "OK"},
		{"expiring", checkIfExpiresLater(in(30)), "FAIL"},
		{"used", checkIfInUse(in(10), used("orn-1")), "OK"},
		{"unused", checkIfInUse(in(10), used("other")), "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { c.run(cfg, "id") })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s", c.name, check.Status, c.want)
		}
	}
}
