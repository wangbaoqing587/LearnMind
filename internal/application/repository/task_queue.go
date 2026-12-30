// Adapted from the upstream project internal/application/repository/task_queue.go (MIT).
// The single SQLite connection claims one job per worker. A conditional epoch
// update fences stale workers on retry, cancellation and process restart.
package repository

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"learnmind/internal/types"
	"time"
)

type TaskQueue struct{ DB *gorm.DB }

func (r TaskQueue) Enqueue(ctx context.Context, op *types.TaskPendingOp) error {
	if op == nil || op.TaskType == "" || op.ScopeID == "" || op.Owner == "" || op.DedupKey == "" || len(op.Payload) == 0 {
		return errors.New("missing operation or scope")
	}
	op.Status = "queued"
	return r.DB.WithContext(ctx).Create(op).Error
}
func (r TaskQueue) Claim(ctx context.Context) (types.TaskPendingOp, error) {
	var op types.TaskPendingOp
	now := time.Now().UTC()
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("status='queued' AND owner NOT IN (SELECT owner FROM task_pending_ops WHERE status='running')").Order("created_at ASC,id ASC").Take(&op).Error; e != nil {
			return e
		}
		res := tx.Model(&op).Where("status='queued'").Updates(map[string]any{"claimed_at": now, "claim_epoch": gorm.Expr("claim_epoch + 1"), "status": "running"})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return tx.First(&op, "id=?", op.ID).Error
	})
	return op, err
}
func (r TaskQueue) Finish(op *types.TaskPendingOp, status, id, problem string) error {
	if op == nil {
		return nil
	}
	updates := map[string]any{"status": status, "result_id": id, "problem": problem}
	if status == "succeeded" {
		updates["paper_draft"] = nil
	}
	res := r.DB.Model(&types.TaskPendingOp{}).Where("owner=? AND id=? AND status='running' AND claim_epoch=?", op.Owner, op.ID, op.ClaimEpoch).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return context.Canceled
	}
	return nil
}
