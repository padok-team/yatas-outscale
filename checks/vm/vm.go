// Package vm checks the virtual machines (≈ yatas-aws's ec2).
package vm

import (
	"sync"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// NoPublicIPID is the check's unique, stable ID. Never reuse or renumber it.
const NoPublicIPID = "OUTSCALE_VM_001"

// VM is a virtual machine reduced to what the checks need.
type VM struct {
	ID       string
	State    string
	PublicIP string
}

// GetVMs lists the VMs of the account.
func GetVMs(s internal.Session) ([]VM, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var vms []VM
	var token *string
	for {
		resp, _, err := s.Client.VmApi.ReadVms(s.Auth).ReadVmsRequest(osc.ReadVmsRequest{
			ResultsPerPage: osc.PtrInt32(1000),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, v := range resp.GetVms() {
			vms = append(vms, VM{ID: v.GetVmId(), State: v.GetState(), PublicIP: v.GetPublicIp()})
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return vms, nil
		}
	}
}

// checkIfNoPublicIP (≈ AWS "EC2s don't have a public IP").
func checkIfNoPublicIP(vms internal.Fetched[VM]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("VMs don't have a public IP", "Check that no VM has a public IP", id)
		internal.Evaluate(cfg, check, vms, "VMs", func(v VM) *internal.Verdict {
			if v.State == "terminated" {
				return nil
			}
			if v.PublicIP != "" {
				return internal.No(v.ID, "VM "+v.ID+" has a public IP")
			}
			return internal.Yes(v.ID, "VM "+v.ID+" has no public IP")
		})
	}
}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	list, err := GetVMs(s)
	vms := internal.Fetch("VMs", list, err)

	internal.RunCategory("VM", c, queue,
		internal.Entry{ID: NoPublicIPID, Run: checkIfNoPublicIP(vms)},
	)
}
