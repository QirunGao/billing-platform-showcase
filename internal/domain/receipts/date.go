package receipts

import (
	"time"
)

// ServiceDateOnly truncates a time to UTC date-only precision.
func ServiceDateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
