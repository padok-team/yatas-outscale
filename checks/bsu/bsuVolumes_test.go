package bsu

import (
	"testing"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

func Test_volumeChecks(t *testing.T) {
	vol := func(state, typ string) internal.Fetched[Volume] {
		return internal.Fetched[Volume]{Items: []Volume{{ID: "vol-1", State: state, Type: typ}}}
	}
	snap := func(state string) internal.Fetched[Snapshot] {
		return internal.Fetched[Snapshot]{Items: []Snapshot{{ID: "snap-1", VolumeID: "vol-1", State: state}}}
	}
	cases := []struct {
		name string
		run  func(commons.CheckConfig, string)
		want string
	}{
		{"has snapshot", checkIfSnapshotsExist(vol("in-use", "gp2"), snap("completed")), "OK"},
		{"pending snapshot", checkIfSnapshotsExist(vol("in-use", "gp2"), snap("pending")), "FAIL"},
		{"attached", checkIfVolumesUsed(vol("in-use", "gp2")), "OK"},
		{"unused", checkIfVolumesUsed(vol("available", "gp2")), "FAIL"},
		{"ssd", checkIfVolumesOnSSD(vol("in-use", "io1")), "OK"},
		{"magnetic", checkIfVolumesOnSSD(vol("in-use", "standard")), "FAIL"},
	}
	for _, c := range cases {
		check := internal.RunCheck(func(cfg commons.CheckConfig) { c.run(cfg, "id") })
		if check.Status != c.want {
			t.Errorf("%s: status = %s, want %s (%+v)", c.name, check.Status, c.want, check.Results)
		}
	}
}
