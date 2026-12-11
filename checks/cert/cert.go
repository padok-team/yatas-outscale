// Package cert checks the server certificates uploaded for load balancers
// (≈ yatas-aws's acm).
package cert

import (
	"sync"
	"time"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// Check IDs are unique and stable. Never reuse or renumber them.
const (
	ValidID      = "OUTSCALE_CERT_001"
	ExpirationID = "OUTSCALE_CERT_002"
	InUseID      = "OUTSCALE_CERT_003"
)

// Certificate is a server certificate reduced to what the checks need.
type Certificate struct {
	ID      string
	ORN     string
	Name    string
	Expires time.Time // zero when unreadable
}

// GetCertificates lists the server certificates of the account.
func GetCertificates(s internal.Session) ([]Certificate, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	resp, _, err := s.Client.ServerCertificateApi.ReadServerCertificates(s.Auth).ReadServerCertificatesRequest(osc.ReadServerCertificatesRequest{}).Execute()
	if err != nil {
		return nil, err
	}
	var certs []Certificate
	for _, c := range resp.GetServerCertificates() {
		certs = append(certs, Certificate{ID: c.GetId(), ORN: c.GetOrn(), Name: c.GetName(), Expires: internal.ParseDate(c.GetExpirationDate())})
	}
	return certs, nil
}

// GetUsedCertificates lists the certificate references of every load balancer
// listener.
func GetUsedCertificates(s internal.Session) ([]string, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	resp, _, err := s.Client.LoadBalancerApi.ReadLoadBalancers(s.Auth).ReadLoadBalancersRequest(osc.ReadLoadBalancersRequest{}).Execute()
	if err != nil {
		return nil, err
	}
	var used []string
	for _, lb := range resp.GetLoadBalancers() {
		for _, l := range lb.GetListeners() {
			if ref := l.GetServerCertificateId(); ref != "" {
				used = append(used, ref)
			}
		}
	}
	return used, nil
}

// checkExpiry fails the certificates expiring before now+margin.
func checkExpiry(certs internal.Fetched[Certificate], name, description string, margin time.Duration) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck(name, description, id)
		internal.Evaluate(cfg, check, certs, "server certificates", func(c Certificate) *internal.Verdict {
			if c.Expires.IsZero() {
				return internal.No(c.Name, "Unable to evaluate: certificate "+c.Name+" has no readable expiration date")
			}
			msg := "Certificate " + c.Name + " expires on " + c.Expires.Format("2006-01-02")
			if c.Expires.Before(time.Now().Add(margin)) {
				return internal.No(c.Name, msg)
			}
			return internal.Yes(c.Name, msg)
		})
	}
}

// checkIfValid (≈ AWS "ACM certificates are valid").
func checkIfValid(certs internal.Fetched[Certificate]) func(commons.CheckConfig, string) {
	return checkExpiry(certs, "Server certificates are valid", "Check that no server certificate has expired", 0)
}

// checkIfExpiresLater (≈ AWS "ACM certificate expires in more than 90 days").
func checkIfExpiresLater(certs internal.Fetched[Certificate]) func(commons.CheckConfig, string) {
	return checkExpiry(certs, "Server certificates expire in more than 90 days", "Check that no server certificate expires within 90 days", 90*24*time.Hour)
}

// checkIfInUse (≈ AWS "ACM certificates are used").
func checkIfInUse(certs internal.Fetched[Certificate], used internal.Fetched[string]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("Server certificates are used", "Check that every server certificate is attached to a load balancer listener", id)
		if used.Failed(&check, "load balancer listeners") {
			cfg.Queue <- check
			return
		}
		refs := map[string]bool{}
		for _, r := range used.Items {
			refs[r] = true
		}
		internal.Evaluate(cfg, check, certs, "server certificates", func(c Certificate) *internal.Verdict {
			// A listener references the certificate by its ORN (or ID).
			if refs[c.ORN] || refs[c.ID] {
				return internal.Yes(c.Name, "Certificate "+c.Name+" is used")
			}
			return internal.No(c.Name, "Certificate "+c.Name+" is not used by any listener")
		})
	}
}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	certList, err := GetCertificates(s)
	certs := internal.Fetch("server certificates", certList, err)
	usedList, err := GetUsedCertificates(s)
	used := internal.Fetch("load balancer listeners", usedList, err)

	internal.RunCategory("CERT", c, queue,
		internal.Entry{ID: ValidID, Run: checkIfValid(certs)},
		internal.Entry{ID: ExpirationID, Run: checkIfExpiresLater(certs)},
		internal.Entry{ID: InUseID, Run: checkIfInUse(certs, used)},
	)
}
