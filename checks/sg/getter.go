package sg

import (
	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

const pageSize = int32(1000)

// Rule is an inbound Security Group rule reduced to what the checks need.
type Rule struct {
	Protocol string // "tcp", "udp", "icmp" or "-1" (all)
	From, To int32
	IPRanges []string
}

// SecurityGroup is a Security Group and its inbound rules.
type SecurityGroup struct {
	ID    string
	Name  string
	Rules []Rule
}

// GetSecurityGroups lists the Security Groups of the account.
func GetSecurityGroups(s internal.Session) ([]SecurityGroup, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var groups []SecurityGroup
	var token *string
	for {
		resp, _, err := s.Client.SecurityGroupApi.ReadSecurityGroups(s.Auth).ReadSecurityGroupsRequest(osc.ReadSecurityGroupsRequest{
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, g := range resp.GetSecurityGroups() {
			sg := SecurityGroup{ID: g.GetSecurityGroupId(), Name: g.GetSecurityGroupName()}
			for _, r := range g.GetInboundRules() {
				sg.Rules = append(sg.Rules, Rule{Protocol: r.GetIpProtocol(), From: r.GetFromPortRange(), To: r.GetToPortRange(), IPRanges: r.GetIpRanges()})
			}
			groups = append(groups, sg)
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return groups, nil
		}
	}
}
