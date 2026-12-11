// Package oos checks the Object Storage buckets (≈ yatas-aws's s3). OOS offers no
// replication nor Public Access Block API.
package oos

import (
	"fmt"
	"sync"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// Check IDs are unique and stable. Never reuse or renumber them.
const (
	EncryptionID = "OUTSCALE_OOS_001"
	VersioningID = "OUTSCALE_OOS_002"
	ObjectLockID = "OUTSCALE_OOS_003"
	LifecycleID  = "OUTSCALE_OOS_004"
	NotPublicID  = "OUTSCALE_OOS_005"
)

// evaluate passes the buckets whose setting equals want.
func evaluate(cfg commons.CheckConfig, check commons.Check, buckets internal.Fetched[Bucket], get func(Bucket) Setting, want bool, ok, ko string) {
	internal.Evaluate(cfg, check, buckets, "OOS buckets", func(b Bucket) *internal.Verdict {
		s := get(b)
		if s.Err != nil {
			return internal.No(b.Name, fmt.Sprintf("Unable to evaluate bucket %s: %v", b.Name, s.Err))
		}
		if s.On == want {
			return internal.Yes(b.Name, "Bucket "+b.Name+" "+ok)
		}
		return internal.No(b.Name, "Bucket "+b.Name+" "+ko)
	})
}

// checkIfEncrypted (≈ AWS "S3 are encrypted").
func checkIfEncrypted(buckets internal.Fetched[Bucket]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("OOS buckets are encrypted", "Check that every bucket has default server-side encryption", id)
		evaluate(cfg, check, buckets, func(b Bucket) Setting { return b.Encryption }, true, "is encrypted", "has no default encryption")
	}
}

// checkIfVersioned (≈ AWS "S3 buckets are versioned").
func checkIfVersioned(buckets internal.Fetched[Bucket]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("OOS buckets are versioned", "Check that every bucket has versioning enabled", id)
		evaluate(cfg, check, buckets, func(b Bucket) Setting { return b.Versioning }, true, "is versioned", "is not versioned")
	}
}

// checkIfObjectLock (≈ AWS "S3 buckets have the object lock option enabled").
func checkIfObjectLock(buckets internal.Fetched[Bucket]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("OOS buckets have object lock enabled", "Check that every bucket has object lock enabled", id)
		evaluate(cfg, check, buckets, func(b Bucket) Setting { return b.ObjectLock }, true, "has object lock", "has no object lock")
	}
}

// checkIfLifecycle (≈ AWS "S3 buckets have a deletion policy").
func checkIfLifecycle(buckets internal.Fetched[Bucket]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("OOS buckets have a lifecycle policy", "Check that every bucket has lifecycle rules", id, "Good Practice")
		evaluate(cfg, check, buckets, func(b Bucket) Setting { return b.Lifecycle }, true, "has lifecycle rules", "has no lifecycle rule")
	}
}

// checkIfNotPublic (≈ AWS "S3 bucket have public access block enabled"): without
// that API, the ACL and the bucket policy are inspected instead.
func checkIfNotPublic(buckets internal.Fetched[Bucket]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewCheck("OOS buckets are not public", "Check that no bucket ACL or policy grants access to everyone", id)
		evaluate(cfg, check, buckets, func(b Bucket) Setting { return b.Public }, false, "is not public", "is open to everyone")
	}
}

func RunChecks(wg *sync.WaitGroup, s internal.Session, c *commons.Config, queue chan []commons.Check) {
	list, err := GetBuckets(s)
	buckets := internal.Fetch("OOS buckets", list, err)

	internal.RunCategory("OOS", c, queue,
		internal.Entry{ID: EncryptionID, Run: checkIfEncrypted(buckets)},
		internal.Entry{ID: VersioningID, Run: checkIfVersioned(buckets)},
		internal.Entry{ID: ObjectLockID, Run: checkIfObjectLock(buckets)},
		internal.Entry{ID: LifecycleID, Run: checkIfLifecycle(buckets)},
		internal.Entry{ID: NotPublicID, Run: checkIfNotPublic(buckets)},
	)
}
