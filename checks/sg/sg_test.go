package sg

import (
	"errors"
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func run(g internal.Fetched[SecurityGroup]) commons.Check {
	return internal.RunCheck(func(c commons.CheckConfig) { checkIfNotOpenToWorld(g)(c, NotOpenToWorldID) })
}

func Test_checkIfNotOpenToWorld(t *testing.T) {
	world := []string{"0.0.0.0/0"}
	cases := []struct {
		name string
		g    internal.Fetched[SecurityGroup]
		want string
	}{
		{"https only", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"tcp", 443, 443, world}}}}}, "OK"},
		{"ssh from private range", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"tcp", 22, 22, []string{"10.0.0.0/16"}}}}}}, "OK"},
		{"icmp from world", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"icmp", -1, -1, world}}}}}, "OK"},
		{"ssh from world", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"tcp", 22, 22, world}}}}}, "FAIL"},
		{"all ports from world", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"-1", 0, 0, world}}}}}, "FAIL"},
		{"wide tcp range", internal.Fetched[SecurityGroup]{Items: []SecurityGroup{{ID: "sg-1", Rules: []Rule{{"tcp", 0, 65535, world}}}}}, "FAIL"},
		{"fetch error", internal.Fetched[SecurityGroup]{Err: errors.New("401")}, "FAIL"},
	}
	for _, c := range cases {
		check := run(c.g)
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
		if check.Categories[len(check.Categories)-1] != "HDS" {
			t.Errorf("%s: not tagged HDS", c.name)
		}
	}
}
