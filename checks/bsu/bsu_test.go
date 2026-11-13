package bsu

import (
	"errors"
	"testing"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_checkIfSnapshotsRecent(t *testing.T) {
	ref := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	now = func() time.Time { return ref }
	defer func() { now = time.Now }()

	vols := internal.Fetched[Volume]{Items: []Volume{{ID: "vol-1"}}}
	snap := func(state string, age time.Duration) internal.Fetched[Snapshot] {
		return internal.Fetched[Snapshot]{Items: []Snapshot{{ID: "snap-1", VolumeID: "vol-1", State: state, Created: ref.Add(-age)}}}
	}
	cases := []struct {
		name  string
		snaps internal.Fetched[Snapshot]
		want  string
	}{
		{"recent", snap("completed", time.Hour), "OK"},
		{"too old", snap("completed", 48*time.Hour), "FAIL"},
		{"recent but not completed", snap("pending", time.Hour), "FAIL"},
		{"no snapshot", internal.Fetched[Snapshot]{}, "FAIL"},
		{"fetch error", internal.Fetched[Snapshot]{Err: errors.New("401")}, "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { checkIfSnapshotsRecent(vols, c.snaps)(cfg, SnapshotsRecentID) })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
		if check.Categories[len(check.Categories)-1] != "HDS" {
			t.Errorf("%s: not tagged HDS: %v", c.name, check.Categories)
		}
	}
}
