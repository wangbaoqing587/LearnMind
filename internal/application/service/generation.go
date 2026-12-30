package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"learnmind/internal/application/repository"
	"learnmind/internal/types"
	"time"
)

type Generation = types.TaskPendingOp
type GenerateRequest struct {
	RequestID, Kind string
	Course          Range
	Exam            ExamRequest
}
type JobAction struct{ ID, Action string }

func (s Session) Enqueue(in GenerateRequest) (Generation, error) {
	var job Generation
	if uuid.Validate(in.RequestID) != nil {
		return job, Problem("请求编号无效")
	}
	switch in.Kind {
	case "course":
		in.Exam = ExamRequest{}
	case "paper":
		in.Course = Range{}
	default:
		return job, Problem("未知的生成任务")
	}
	raw, e := json.Marshal(struct {
		Course Range
		Exam   ExamRequest
	}{in.Course, in.Exam})
	if e != nil || len(raw) > 32768 {
		return job, Problem("任务参数无效")
	}
	err := s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		e := tx.Where("owner=? AND dedup_key=?", s.User, in.RequestID).Take(&job).Error
		if e == nil {
			if job.TaskType != in.Kind || !bytes.Equal(job.Payload, raw) {
				return Problem("该请求编号已用于其他操作")
			}
			return nil
		}
		if !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		id := in.Course.DocumentID
		if in.Kind == "paper" {
			req := in.Exam
			if !req.Practice {
				var task Task
				if tx.Where("owner=? AND id=?", s.User, req.TaskID).First(&task).Error != nil {
					return Missing
				}
				req.CourseID = task.CourseID
			}
			id = req.DocumentID
			if req.CourseID != "" {
				var course Course
				if tx.Select("document_id").Where("owner=? AND id=?", s.User, req.CourseID).First(&course).Error != nil {
					return Missing
				}
				id = course.DocumentID
			}
		}
		var doc Document
		if tx.Select("id", "status").Where("owner=? AND id=?", s.User, id).First(&doc).Error != nil {
			return Missing
		}
		if doc.Status != "ready" {
			return Problem("资料尚未就绪")
		}
		var pending []Generation
		if e = tx.Where("owner=? AND status IN ('queued','running')", s.User).Find(&pending).Error; e != nil {
			return e
		}
		for _, p := range pending {
			if p.TaskType == in.Kind && bytes.Equal(p.Payload, raw) {
				job = p
				return nil
			}
		}
		if len(pending) >= 3 {
			return Problem("请等待已有任务结束")
		}
		job = Generation{ID: uuid.NewString(), Owner: s.User, ScopeID: id, TaskType: in.Kind, DedupKey: in.RequestID, Payload: raw}
		return repository.TaskQueue{DB: tx}.Enqueue(s.Context, &job)
	})
	if err == nil {
		s.wakeGeneration()
	}
	return job, err
}
func (s Session) GenerationAction(in JobAction) (Generation, error) {
	var job Generation
	if e := s.Load(in.ID, &job); e != nil {
		return job, e
	}
	switch in.Action {
	case "status":
		return job, nil
	case "cancel", "retry":
		from, to := []string{"queued", "running"}, "canceled"
		if in.Action == "retry" {
			from, to = []string{"failed", "canceled"}, "queued"
		}
		result := s.Scope().Model(&Generation{}).Where("id=? AND claim_epoch=? AND status IN ?", job.ID, job.ClaimEpoch, from).Updates(map[string]any{"status": to, "problem": ""})
		if result.Error != nil {
			return job, result.Error
		}
		if result.RowsAffected > 0 {
			if in.Action == "cancel" {
				if cancel, ok := s.running.Load(runID(job)); ok {
					cancel.(context.CancelFunc)()
				}
			} else {
				s.wakeGeneration()
			}
		}
		job = Generation{}
		e := s.Load(in.ID, &job)
		return job, e
	case "delete":
		if job.Status != "succeeded" && job.Status != "failed" && job.Status != "canceled" {
			return job, Problem("仅已完成、失败或已取消的记录可以删除")
		}
		result := s.Scope().Where("id=? AND status IN ?", job.ID, []string{"succeeded", "failed", "canceled"}).Delete(&Generation{})
		if result.Error != nil {
			return job, result.Error
		}
		if result.RowsAffected != 1 {
			return job, Missing
		}
		return Generation{}, nil
	}
	return job, Problem("无效操作")
}
func runID(job Generation) string { return fmt.Sprintf("%s/%d", job.ID, job.ClaimEpoch) }
func (s *Store) wakeGeneration() {
	select {
	case s.generations <- struct{}{}:
	default:
	}
}
func (s *Store) processGenerations() {
	defer s.workers.Done()
	queue := repository.TaskQueue{DB: s.DB}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for s.ctx.Err() == nil {
		job, e := queue.Claim(s.ctx)
		if e != nil {
			select {
			case <-s.ctx.Done():
				return
			case <-s.generations:
			case <-ticker.C:
			}
			continue
		}
		s.runGeneration(job)
	}
}
func (s *Store) runGeneration(job Generation) {
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Minute)
	defer cancel()
	s.running.Store(runID(job), cancel)
	defer s.running.Delete(runID(job))
	a := Session{Store: s, User: job.Owner, Context: ctx}
	lock := &a.userLocks().generation
	lock.Lock()
	defer lock.Unlock()
	var current Generation
	if a.Load(job.ID, &current) != nil || current.ClaimEpoch != job.ClaimEpoch || current.Status != "running" {
		return
	}
	var in GenerateRequest
	e := json.Unmarshal(job.Payload, &in)
	if e == nil {
		switch job.TaskType {
		case "course":
			_, e = a.draft(in.Course, &job)
		case "paper":
			_, e = a.newPaper(in.Exam, &job)
		default:
			e = Missing
		}
	}
	if e == nil || s.ctx.Err() != nil {
		return
	}
	reason := "生成中断，请重试"
	var p Problem
	if errors.As(e, &p) {
		reason = p.Error()
	}
	if ctx.Err() == context.DeadlineExceeded {
		reason = "生成超时，请缩小范围后重试"
	}
	_ = repository.TaskQueue{DB: s.DB}.Finish(&job, "failed", "", reason)
}

// Persist domain results and task state atomically. If cancellation won the
// race, rollback the created course or paper together with the task change.
func finishGenerated(tx *gorm.DB, job *Generation, id string) error {
	return repository.TaskQueue{DB: tx}.Finish(job, "succeeded", id, "")
}
