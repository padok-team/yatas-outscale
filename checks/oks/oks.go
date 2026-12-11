// Package oks checks the managed Kubernetes clusters (≈ yatas-aws's eks). OKS has
// its own API, outside osc-sdk-go, which only accepts the keys of the root user.
package oks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// RestrictedAPIID is the check's unique, stable ID. Never reuse or renumber it.
const RestrictedAPIID = "OUTSCALE_OKS_001"

// regions are the regions where the OKS API exists.
var regions = map[string]bool{"eu-west-2": true, "cloudgouv-eu-west-1": true}

// Cluster is an OKS cluster reduced to what the checks need.
type Cluster struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	AdminWhitelist []string `json:"admin_whitelist"`
}

type page struct {
	Clusters   []Cluster
	Pagination struct {
		Cursor *struct {
			Next string `json:"next_cursor"`
		} `json:"cursor"`
		Offset *struct {
			Page  int `json:"page"`
			Total int `json:"total"`
		} `json:"offset"`
	}
}

// GetClusters lists the OKS clusters of the target's region.
func GetClusters(s internal.Session) ([]Cluster, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	if !regions[s.Target.Region] {
		return nil, nil
	}
	keys, ok := s.Auth.Value(osc.ContextAWSv4).(osc.AWSv4)
	if !ok {
		return nil, internal.ErrNoSession
	}
	base := "https://api." + s.Target.Region + ".oks.outscale.com/api/v2/clusters/all"
	return listClusters(&http.Client{Timeout: 30 * time.Second}, base, keys.AccessKey, keys.SecretKey)
}

func listClusters(client *http.Client, base, accessKey, secretKey string) ([]Cluster, error) {
	var clusters []Cluster
	seen := map[string]bool{}
	query := url.Values{"limit": {"100"}}
	for {
		req, err := http.NewRequest(http.MethodGet, base+"?"+query.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("AccessKey", accessKey)
		req.Header.Set("SecretKey", secretKey)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		var p page
		if resp.StatusCode == http.StatusOK {
			err = json.NewDecoder(resp.Body).Decode(&p)
		} else {
			err = fmt.Errorf("OKS API answered %s (it only accepts root user keys)", resp.Status)
		}
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		added := 0
		for _, c := range p.Clusters {
			if !seen[c.ID] {
				seen[c.ID] = true
				clusters = append(clusters, c)
				added++
			}
		}
		cursor, offset := p.Pagination.Cursor, p.Pagination.Offset
		switch {
		case added == 0:
			return clusters, nil
		case cursor != nil && cursor.Next != "":
			query.Set("cursor", cursor.Next)
		case offset != nil && len(clusters) < offset.Total:
			query.Set("page", fmt.Sprint(offset.Page+1))
		default:
			return clusters, nil
		}
	}
}

// checkIfAPIRestricted (≈ AWS "EKS clusters have private endpoint or strict
// public access"): the Kubernetes API has a whitelist that is not the whole
// Internet. An empty whitelist is reported, as its meaning is not documented.
func checkIfAPIRestricted(clusters internal.Fetched[Cluster]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("OKS clusters restrict access to their API", "Check that every OKS cluster has an admin whitelist that is not open to the world", id)
		internal.Evaluate(cfg, check, clusters, "OKS clusters", func(c Cluster) *internal.Verdict {
			if len(c.AdminWhitelist) == 0 {
				return internal.No(c.Name, "Cluster "+c.Name+" has no admin whitelist")
			}
			for _, cidr := range c.AdminWhitelist {
				if cidr == "0.0.0.0/0" || cidr == "::/0" {
					return internal.No(c.Name, "Cluster "+c.Name+" API is open to "+cidr)
				}
			}
			return internal.Yes(c.Name, "Cluster "+c.Name+" API is restricted by a whitelist")
		})
	}
}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	list, err := GetClusters(s)
	clusters := internal.Fetch("OKS clusters", list, err)

	internal.RunCategory("OKS", c, queue,
		internal.Entry{ID: RestrictedAPIID, Run: checkIfAPIRestricted(clusters)},
	)
}
