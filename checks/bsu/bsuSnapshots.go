package bsu

import (
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// SnapshotsRecentID is the check's unique, stable ID (OUTSCALE_<CATEGORY>_<NNN>).
// Users reference it in `.yatas.yml`, so never reuse or renumber it.
const SnapshotsRecentID = "OUTSCALE_BSU_001"

// snapshotMaxAge is how old the latest completed snapshot of a volume may be.
const snapshotMaxAge = 24 * time.Hour

// now is replaced by the tests.
var now = time.Now

// checkIfSnapshotsRecent (≈ AWS "EC2's snapshots are younger than a day old"):
// every BSU volume has a completed snapshot younger than 24 hours. Outscale has
// no point-in-time recovery for block storage, so snapshot recency is the
// closest backup signal (see README "Coverage").
func checkIfSnapshotsRecent(volumes internal.Fetched[Volume], snapshots internal.Fetched[Snapshot]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("BSU volumes have a snapshot younger than a day", "Check that every BSU volume has a completed snapshot younger than 24 hours", id)
		if snapshots.Failed(&check, "BSU snapshots") {
			cfg.Queue <- check
			return
		}
		latest := map[string]time.Time{}
		for _, sn := range snapshots.Items {
			if sn.State == "completed" && sn.Created.After(latest[sn.VolumeID]) {
				latest[sn.VolumeID] = sn.Created
			}
		}
		internal.Evaluate(cfg, check, volumes, "BSU volumes", func(v Volume) *internal.Verdict {
			last, ok := latest[v.ID]
			switch {
			case !ok:
				return internal.No(v.ID, "Volume "+v.ID+" has no completed snapshot")
			case now().Sub(last) > snapshotMaxAge:
				return internal.No(v.ID, "Volume "+v.ID+" latest snapshot is older than 24h ("+last.Format(time.RFC3339)+")")
			default:
				return internal.Yes(v.ID, "Volume "+v.ID+" has a snapshot younger than 24h")
			}
		})
	}
}
