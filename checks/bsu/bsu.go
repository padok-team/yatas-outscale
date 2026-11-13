package bsu

import (
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	volList, err := GetVolumes(s)
	volumes := internal.Fetch("BSU volumes", volList, err)
	snapList, err := GetSnapshots(s)
	snapshots := internal.Fetch("BSU snapshots", snapList, err)

	internal.RunCategory("BSU", c, queue,
		internal.Entry{ID: SnapshotsRecentID, Run: checkIfSnapshotsRecent(volumes, snapshots)},
	)
}
