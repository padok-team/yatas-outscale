package bsu

import (
	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// Check IDs are unique and stable. Never reuse or renumber them.
const (
	SnapshotsExistID = "OUTSCALE_BSU_002"
	VolumesUsedID    = "OUTSCALE_BSU_003"
	VolumeTypeID     = "OUTSCALE_BSU_004"
)

// checkIfSnapshotsExist (≈ AWS "EC2 have snapshots"): every volume has at least
// one completed snapshot, whatever its age.
func checkIfSnapshotsExist(volumes internal.Fetched[Volume], snapshots internal.Fetched[Snapshot]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("BSU volumes have snapshots", "Check that every BSU volume has a completed snapshot", id)
		if snapshots.Failed(&check, "BSU snapshots") {
			cfg.Queue <- check
			return
		}
		done := map[string]bool{}
		for _, s := range snapshots.Items {
			if s.State == "completed" {
				done[s.VolumeID] = true
			}
		}
		internal.Evaluate(cfg, check, volumes, "BSU volumes", func(v Volume) *internal.Verdict {
			if done[v.ID] {
				return internal.Yes(v.ID, "Volume "+v.ID+" has a snapshot")
			}
			return internal.No(v.ID, "Volume "+v.ID+" has no completed snapshot")
		})
	}
}

// checkIfVolumesUsed (≈ AWS "EC2's volumes are unused").
func checkIfVolumesUsed(volumes internal.Fetched[Volume]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("BSU volumes are used", "Check that no BSU volume is left unattached", id)
		internal.Evaluate(cfg, check, volumes, "BSU volumes", func(v Volume) *internal.Verdict {
			if v.State == "in-use" {
				return internal.Yes(v.ID, "Volume "+v.ID+" is attached")
			}
			return internal.No(v.ID, "Volume "+v.ID+" is unused (state "+v.State+")")
		})
	}
}

// checkIfVolumesOnSSD (≈ AWS "EC2 are using GP3"): Outscale has no gp3, so the
// closest rule is to avoid the previous-generation magnetic "standard" type.
func checkIfVolumesOnSSD(volumes internal.Fetched[Volume]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("BSU volumes use SSD types", "Check that no BSU volume uses the magnetic standard type", id)
		internal.Evaluate(cfg, check, volumes, "BSU volumes", func(v Volume) *internal.Verdict {
			if v.Type == "standard" {
				return internal.No(v.ID, "Volume "+v.ID+" is a magnetic standard volume")
			}
			return internal.Yes(v.ID, "Volume "+v.ID+" is of type "+v.Type)
		})
	}
}
