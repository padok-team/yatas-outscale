package oks

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfAPIRestricted(t *testing.T) {
	cases := []struct {
		whitelist []string
		want      string
	}{
		{[]string{"203.0.113.0/24"}, "OK"},
		{[]string{"203.0.113.0/24", "0.0.0.0/0"}, "FAIL"},
		{nil, "FAIL"},
	}
	for _, c := range cases {
		in := internal.Fetched[Cluster]{Items: []Cluster{{ID: "1", Name: "c", AdminWhitelist: c.whitelist}}}
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfAPIRestricted(in)(cfg, RestrictedAPIID) })
		if check.Status != c.want {
			t.Errorf("%v: status = %s, want %s", c.whitelist, check.Status, c.want)
		}
	}
}

func Test_listClusters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("AccessKey") != "ak":
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Query().Get("cursor") == "":
			w.Write([]byte(`{"Clusters":[{"id":"1","admin_whitelist":["10.0.0.0/8"]}],"Pagination":{"cursor":{"next_cursor":"n"}}}`))
		default:
			w.Write([]byte(`{"Clusters":[{"id":"2"}],"Pagination":{"cursor":{"next_cursor":null}}}`))
		}
	}))
	defer srv.Close()

	got, err := listClusters(srv.Client(), srv.URL, "ak", "sk")
	if err != nil || len(got) != 2 || got[0].AdminWhitelist[0] != "10.0.0.0/8" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := listClusters(srv.Client(), srv.URL, "bad", "sk"); err == nil {
		t.Fatal("an unauthorized call must be an error, not an empty list")
	}
}
