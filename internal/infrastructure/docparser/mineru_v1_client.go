// Adapted from upstream internal/infrastructure/docparser/mineru_v1_client.go (MIT). See licenses/ThirdPartyNotices.txt.
package docparser

import (
	"time"
)

const (
	mineruV1PollInitial  = 2 * time.Second
	mineruV1PollMax      = 30 * time.Second
	mineruV1APITimeout   = 30 * time.Second
	mineruV1MaxZipBytes  = 1 << 30
	mineruV1CancelBudget = 10 * time.Second
)
