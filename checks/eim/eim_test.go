package eim

import (
	"errors"
	"testing"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_eimChecks(t *testing.T) {
	key := func(days int) internal.Fetched[AccessKey] {
		return internal.Fetched[AccessKey]{Items: []AccessKey{{ID: "k", User: "u", Created: time.Now().AddDate(0, 0, -days)}}}
	}
	pol := func(docs ...string) internal.Fetched[UserPolicies] {
		return internal.Fetched[UserPolicies]{Items: []UserPolicies{{User: "u", Documents: docs}}}
	}
	user := func(login bool) internal.Fetched[User] {
		return internal.Fetched[User]{Items: []User{{Name: "u", ConsoleLogin: login}}}
	}
	doc := func(effect, element, action string) string {
		return `{"Statement":[{"Effect":"` + effect + `","` + element + `":["` + action + `"],"Resource":["*"]}]}`
	}
	cases := []struct {
		name string
		run  func(commons.CheckConfig, string)
		want string
	}{
		{"recent key", checkIfAccessKeysRecent(key(10)), "OK"},
		{"old key", checkIfAccessKeysRecent(key(100)), "FAIL"},
		{"read only", checkIfUsersCannotElevate(pol(doc("Allow", "Action", "api:Read*"))), "OK"},
		{"all", checkIfUsersCannotElevate(pol(doc("allow", "Action", "*"))), "FAIL"},
		{"iam wildcard", checkIfUsersCannotElevate(pol(doc("Allow", "Action", "iam:*"))), "FAIL"},
		{"link policy", checkIfUsersCannotElevate(pol(doc("Allow", "Action", "api:LinkPolicy"))), "FAIL"},
		{"explicit deny", checkIfUsersCannotElevate(pol(doc("Allow", "Action", "*"), doc("Deny", "Action", "*"))), "OK"},
		{"not action", checkIfUsersCannotElevate(pol(doc("Allow", "NotAction", "api:ReadVms"))), "FAIL"},
		{"unreadable policy", checkIfUsersCannotElevate(pol("not json")), "FAIL"},
		{"fetch error", checkIfUsersCannotElevate(internal.Fetched[UserPolicies]{Err: errors.New("401")}), "FAIL"},
		{"no login", checkIfNoConsoleLogin(user(false)), "OK"},
		{"login", checkIfNoConsoleLogin(user(true)), "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { c.run(cfg, "id") })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
	}
}

func Test_paginate(t *testing.T) {
	data := []string{"a", "b", "c"}
	// A server whose FirstItem is 1-based overlaps by one item: nothing is lost
	// nor duplicated.
	got, err := paginate(func(s string) string { return s }, func(first int32) ([]string, bool, error) {
		start := 0
		if first > 0 {
			start = int(first) - 1
		}
		end := min(start+2, len(data))
		return data[start:end], end < len(data), nil
	})
	if err != nil || len(got) != 3 {
		t.Fatalf("got %v, %v", got, err)
	}
}
