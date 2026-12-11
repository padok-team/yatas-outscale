package lbu

import (
	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// Listener is a front-end listener of a load balancer.
type Listener struct {
	Port     int32
	Protocol string
}

// LoadBalancer is an LBU reduced to what the checks need.
type LoadBalancer struct {
	Name       string
	Type       string // "internet-facing" or "internal"
	Listeners  []Listener
	AccessLogs bool
}

// GetLoadBalancers lists the load balancers (LBU) of the account.
func GetLoadBalancers(s internal.Session) ([]LoadBalancer, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	resp, _, err := s.Client.LoadBalancerApi.ReadLoadBalancers(s.Auth).ReadLoadBalancersRequest(osc.ReadLoadBalancersRequest{}).Execute()
	if err != nil {
		return nil, err
	}
	var lbs []LoadBalancer
	for _, l := range resp.GetLoadBalancers() {
		lb := LoadBalancer{Name: l.GetLoadBalancerName(), Type: l.GetLoadBalancerType()}
		accessLog := l.GetAccessLog()
		lb.AccessLogs = accessLog.GetIsEnabled()
		for _, li := range l.GetListeners() {
			lb.Listeners = append(lb.Listeners, Listener{Port: li.GetLoadBalancerPort(), Protocol: li.GetLoadBalancerProtocol()})
		}
		lbs = append(lbs, lb)
	}
	return lbs, nil
}
