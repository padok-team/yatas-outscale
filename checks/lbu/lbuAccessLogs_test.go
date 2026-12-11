package lbu

import (
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfAccessLogsEnabled(t *testing.T) {
	for enabled, want := range map[bool]string{true: "OK", false: "FAIL"} {
		in := internal.Fetched[LoadBalancer]{Items: []LoadBalancer{{Name: "lb", AccessLogs: enabled}}}
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfAccessLogsEnabled(in)(cfg, AccessLogsID) })
		if check.Status != want {
			t.Errorf("enabled=%v: status = %s, want %s", enabled, check.Status, want)
		}
	}
}
