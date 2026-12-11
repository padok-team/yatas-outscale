package net

import (
	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// pageSize is the page size of the Read* calls (the API maximum is 1000).
const pageSize = int32(1000)

// Net is an Outscale Net (the VPC equivalent).
type Net struct {
	ID      string
	IPRange string
}

// Subnet is a Net's subnet, placed in one Subregion (the AZ equivalent).
type Subnet struct {
	ID        string
	NetID     string
	Subregion string
}

// RouteTable is a route table reduced to what the checks need.
type RouteTable struct {
	ID    string
	NetID string
	// Main is true when the table is the Net's main (default) route table.
	Main bool
	// SubnetIDs are the subnets explicitly linked to the table.
	SubnetIDs []string
	// GatewayIDs are the gateways targeted by its routes (Internet Services are "igw-...").
	GatewayIDs []string
}

// GetNets lists the Nets of the account.
func GetNets(s internal.Session) ([]Net, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var nets []Net
	var token *string
	for {
		resp, _, err := s.Client.NetApi.ReadNets(s.Auth).ReadNetsRequest(osc.ReadNetsRequest{
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, n := range resp.GetNets() {
			nets = append(nets, Net{ID: n.GetNetId(), IPRange: n.GetIpRange()})
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return nets, nil
		}
	}
}

// GetSubnets lists the subnets of the account.
func GetSubnets(s internal.Session) ([]Subnet, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var subnets []Subnet
	var token *string
	for {
		resp, _, err := s.Client.SubnetApi.ReadSubnets(s.Auth).ReadSubnetsRequest(osc.ReadSubnetsRequest{
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, sn := range resp.GetSubnets() {
			subnets = append(subnets, Subnet{ID: sn.GetSubnetId(), NetID: sn.GetNetId(), Subregion: sn.GetSubregionName()})
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return subnets, nil
		}
	}
}

// GetRouteTables lists the route tables of the account.
func GetRouteTables(s internal.Session) ([]RouteTable, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var tables []RouteTable
	var token *string
	for {
		resp, _, err := s.Client.RouteTableApi.ReadRouteTables(s.Auth).ReadRouteTablesRequest(osc.ReadRouteTablesRequest{
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, rt := range resp.GetRouteTables() {
			t := RouteTable{ID: rt.GetRouteTableId(), NetID: rt.GetNetId()}
			for _, l := range rt.GetLinkRouteTables() {
				if l.GetMain() {
					t.Main = true
				} else if l.GetSubnetId() != "" {
					t.SubnetIDs = append(t.SubnetIDs, l.GetSubnetId())
				}
			}
			for _, r := range rt.GetRoutes() {
				if g := r.GetGatewayId(); g != "" {
					t.GatewayIDs = append(t.GatewayIDs, g)
				}
			}
			tables = append(tables, t)
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return tables, nil
		}
	}
}
