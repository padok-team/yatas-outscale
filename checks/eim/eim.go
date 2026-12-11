// Package eim checks the EIM users (≈ yatas-aws's iam).
package eim

import (
	"strings"
	"sync"
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// Check IDs are unique and stable. Never reuse or renumber them.
const (
	AccessKeyAgeID   = "OUTSCALE_EIM_001"
	ElevateRightsID  = "OUTSCALE_EIM_002"
	NoConsoleLoginID = "OUTSCALE_EIM_003"
)

const maxKeyAge = 90 * 24 * time.Hour

// checkIfAccessKeysRecent (≈ AWS "IAM access key younger than 90 days").
func checkIfAccessKeysRecent(keys internal.Fetched[AccessKey]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("EIM access keys are younger than 90 days", "Check that every access key of an EIM user is less than 90 days old", id)
		internal.Evaluate(cfg, check, keys, "access keys", func(k AccessKey) *internal.Verdict {
			if k.Created.IsZero() {
				return internal.No(k.User, "Unable to evaluate: access key "+k.ID+" of "+k.User+" has an unreadable creation date \""+k.RawCreated+"\"")
			}
			if time.Since(k.Created) > maxKeyAge {
				return internal.No(k.User, "Access key "+k.ID+" of "+k.User+" is older than 90 days")
			}
			return internal.Yes(k.User, "Access key "+k.ID+" of "+k.User+" is younger than 90 days")
		})
	}
}

// checkIfUsersCannotElevate (≈ AWS "IAM User can't elevate rights").
func checkIfUsersCannotElevate(policies internal.Fetched[UserPolicies]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("EIM users can't elevate rights", "Check that no EIM user can grant itself more rights through its policies or groups", id)
		internal.Evaluate(cfg, check, policies, "EIM policies", func(u UserPolicies) *internal.Verdict {
			found, err := elevations(u.Documents)
			if err != nil {
				return internal.No(u.User, "Unable to evaluate: unreadable policy on "+u.User+": "+err.Error())
			}
			if len(found) == 0 {
				return internal.Yes(u.User, "User "+u.User+" cannot elevate rights")
			}
			if len(found) > 3 {
				found = append(found[:3], "...")
			}
			return internal.No(u.User, "User "+u.User+" can elevate rights with "+strings.Join(found, ", "))
		})
	}
}

// checkIfNoConsoleLogin (≈ AWS "IAM Non-human users don't have console
// password"). Like yatas-aws, every EIM user is expected to be API-only.
func checkIfNoConsoleLogin(users internal.Fetched[User]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("EIM users can't log in to the console", "Check that EIM users are not allowed to log in to Outscale interfaces", id)
		internal.Evaluate(cfg, check, users, "EIM users", func(u User) *internal.Verdict {
			if u.ConsoleLogin {
				return internal.No(u.Name, "User "+u.Name+" is allowed to log in")
			}
			return internal.Yes(u.Name, "User "+u.Name+" is not allowed to log in")
		})
	}
}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	userList, err := GetUsers(s)
	users := internal.Fetch("EIM users", userList, err)

	// Keys and policies depend on the user list: its error is theirs too.
	keys := internal.Fetched[AccessKey]{Err: users.Err}
	policies := internal.Fetched[UserPolicies]{Err: users.Err}
	if users.Err == nil {
		keyList, err := GetAccessKeys(s, userList)
		keys = internal.Fetch("access keys", keyList, err)
		policyList, err := GetUserPolicies(s, userList)
		policies = internal.Fetch("EIM policies", policyList, err)
	}

	internal.RunCategory("EIM", c, queue,
		internal.Entry{ID: AccessKeyAgeID, Run: checkIfAccessKeysRecent(keys)},
		internal.Entry{ID: ElevateRightsID, Run: checkIfUsersCannotElevate(policies)},
		internal.Entry{ID: NoConsoleLoginID, Run: checkIfNoConsoleLogin(users)},
	)
}
