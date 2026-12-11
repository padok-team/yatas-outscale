package internal

import "time"

// dateLayouts are the date formats returned by the Outscale APIs. Fractional
// seconds are accepted by time.Parse even when a layout omits them.
var dateLayouts = []string{
	time.RFC3339,               // 2006-01-02T15:04:05Z or +00:00
	"2006-01-02T15:04:05Z0700", // +0000
	"2006-01-02T15:04:05",      // no zone: UTC
	"2006-01-02",
}

// ParseDate returns the zero time when the date is unreadable.
func ParseDate(s string) time.Time {
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
