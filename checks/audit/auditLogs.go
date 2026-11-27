package audit

import (
	"time"

	"github.com/padok-team/yatas-outscale/internal"
	"github.com/padok-team/yatas/plugins/commons"
)

// APILogsID is the check's unique, stable ID. Never reuse or renumber it.
const APILogsID = "OUTSCALE_AUDIT_001"

// checkIfAPILogsActive (≈ AWS "AWS Config is enabled", YAMAS DATA_009): the
// account's API logs (ApiLog) contain entries from the last 7 days. Outscale has
// no Config / CloudTrail product, and ApiLog cannot be switched off, so this is a
// best-effort substitute: it proves the logs exist and are readable, not that
// they are regularly reviewed (see README "Coverage").
func checkIfAPILogsActive(logs internal.Fetched[time.Time]) func(commons.CheckConfig, string) {
	return func(cfg commons.CheckConfig, id string) {
		check := internal.NewHDSCheck("API logs are available", "Check that the account's API logs contain entries from the last 7 days", id)
		internal.Evaluate(cfg, check, logs, "API logs", func(last time.Time) *internal.Verdict {
			if last.IsZero() {
				return internal.No("api-logs", "No API log entry in the last 7 days")
			}
			return internal.Yes("api-logs", "API logs are active (latest entry "+last.Format("2006-01-02T15:04:05Z07:00")+")")
		})
	}
}
