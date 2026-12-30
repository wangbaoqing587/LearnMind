// Adapted from upstream internal/application/repository/time_utc.go (MIT). See licenses/ThirdPartyNotices.txt.
package repository

import (
	"time"
)

func normalizeTimeUTC(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.UTC()
}
