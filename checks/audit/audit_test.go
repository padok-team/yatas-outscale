package audit

import (
	"errors"
	"testing"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfAPILogsActive(t *testing.T) {
	cases := []struct {
		name string
		in   internal.Fetched[time.Time]
		want string
	}{
		{"active", internal.Fetched[time.Time]{Items: []time.Time{time.Now()}}, "OK"},
		{"no entry", internal.Fetched[time.Time]{Items: []time.Time{{}}}, "FAIL"},
		{"fetch error", internal.Fetched[time.Time]{Err: errors.New("403")}, "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfAPILogsActive(c.in)(cfg, APILogsID) })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
	}
}
