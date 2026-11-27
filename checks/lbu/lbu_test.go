package lbu

import (
	"errors"
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfHTTPSOnly(t *testing.T) {
	lb := func(typ string, protos ...string) internal.Fetched[LoadBalancer] {
		l := LoadBalancer{Name: "lb", Type: typ}
		for _, p := range protos {
			l.Listeners = append(l.Listeners, Listener{Port: 1, Protocol: p})
		}
		return internal.Fetched[LoadBalancer]{Items: []LoadBalancer{l}}
	}
	cases := []struct {
		name string
		in   internal.Fetched[LoadBalancer]
		want string
	}{
		{"https", lb("internet-facing", "HTTPS"), "OK"},
		{"ssl", lb("internet-facing", "SSL"), "OK"},
		{"http", lb("internet-facing", "HTTP"), "FAIL"},
		{"mixed", lb("internet-facing", "HTTPS", "TCP"), "FAIL"},
		{"internal http is ignored", lb("internal", "HTTP"), "OK"},
		{"fetch error", internal.Fetched[LoadBalancer]{Err: errors.New("401")}, "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfHTTPSOnly(c.in)(cfg, HTTPSOnlyID) })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
	}
}
