package bsu

import (
	"time"

	osc "github.com/outscale/osc-sdk-go/v2"
	"github.com/padok-team/yatas-outscale/internal"
)

// pageSize is the page size of the Read* calls (the API maximum is 1000).
const pageSize = int32(1000)

// Volume is a BSU volume reduced to what the checks need.
type Volume struct {
	ID    string
	State string
	Type  string // standard (magnetic), gp2 or io1
}

// Snapshot is a BSU snapshot reduced to what the checks need.
type Snapshot struct {
	ID       string
	VolumeID string
	State    string
	Created  time.Time
}

// GetVolumes lists the BSU volumes of the account.
func GetVolumes(s internal.Session) ([]Volume, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	var volumes []Volume
	var token *string
	for {
		resp, _, err := s.Client.VolumeApi.ReadVolumes(s.Auth).ReadVolumesRequest(osc.ReadVolumesRequest{
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, v := range resp.GetVolumes() {
			volumes = append(volumes, Volume{ID: v.GetVolumeId(), State: v.GetState(), Type: v.GetVolumeType()})
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return volumes, nil
		}
	}
}

// GetSnapshots lists the snapshots owned by the account. ReadSnapshots also
// returns the snapshots shared with it, so the listing is restricted to its own
// account ID.
func GetSnapshots(s internal.Session) ([]Snapshot, error) {
	if err := s.Valid(); err != nil {
		return nil, err
	}
	accounts, _, err := s.Client.AccountApi.ReadAccounts(s.Auth).ReadAccountsRequest(osc.ReadAccountsRequest{}).Execute()
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, a := range accounts.GetAccounts() {
		ids = append(ids, a.GetAccountId())
	}

	var snapshots []Snapshot
	var token *string
	for {
		resp, _, err := s.Client.SnapshotApi.ReadSnapshots(s.Auth).ReadSnapshotsRequest(osc.ReadSnapshotsRequest{
			Filters:        &osc.FiltersSnapshot{AccountIds: &ids},
			ResultsPerPage: osc.PtrInt32(pageSize),
			NextPageToken:  token,
		}).Execute()
		if err != nil {
			return nil, err
		}
		for _, sn := range resp.GetSnapshots() {
			created := internal.ParseDate(sn.GetCreationDate())
			snapshots = append(snapshots, Snapshot{ID: sn.GetSnapshotId(), VolumeID: sn.GetVolumeId(), State: sn.GetState(), Created: created})
		}
		if token = resp.NextPageToken; internal.Deref(token) == "" {
			return snapshots, nil
		}
	}
}
