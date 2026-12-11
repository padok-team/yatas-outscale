package internal

import (
	"testing"
	"time"
)

func Test_ParseDate(t *testing.T) {
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, s := range []string{
		"2026-01-02T03:04:05Z",
		"2026-01-02T03:04:05+00:00",
		"2026-01-02T03:04:05+0000",
		"2026-01-02T03:04:05.000+0000",
		"2026-01-02T03:04:05",
	} {
		if got := ParseDate(s); !got.Truncate(time.Second).Equal(want) {
			t.Errorf("%s: got %v", s, got)
		}
	}
	if !ParseDate("garbage").IsZero() {
		t.Error("garbage must give the zero time")
	}
}
