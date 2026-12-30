// Adapted from the upstream project internal/types/task_pending_op.go (MIT).
// A private learner owns each operation. Keep completed status for refresh.
package types

import (
	"encoding/json"
	"time"
)

type TaskPendingOp struct {
	ID                   string `gorm:"primaryKey"`
	Owner                string `json:"-" gorm:"uniqueIndex:idx_request"`
	TaskType             string
	TaskID               string          `gorm:"-" json:",omitempty"`
	ScopeID              string          `gorm:"index"`
	DedupKey             string          `json:"-" gorm:"uniqueIndex:idx_request"`
	PaperDraft           []byte          `json:"-"`
	Payload              json.RawMessage `json:"-"`
	CreatedAt, UpdatedAt time.Time
	ClaimedAt            *time.Time
	ClaimEpoch           int64  `json:"-" gorm:"not null;default:0"`
	Status               string `gorm:"index"`
	Problem, ResultID    string
}
