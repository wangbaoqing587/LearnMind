package service

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"learnmind/internal/application/repository"
	"os"
	"strings"
	"testing"
	"time"
)

func waitForJob(t *testing.T, a Session, id, status string) Generation {
	t.Helper()
	var job Generation
	for i := 0; i < 300; i++ {
		var e error
		job, e = a.GenerationAction(JobAction{ID: id, Action: "status"})
		success(t, e)
		if job.Status == status {
			return job
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("unexpected job status", job.Status, job.Problem)
	return job
}
func TestGenerationCancellationAndFencing(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "owner@example.invalid")
	b, _ := register(t, store, "other@example.invalid")
	d, _ := data(t, a)
	req := GenerateRequest{Kind: "course", RequestID: uuid.NewString(), Course: Range{DocumentID: d.ID}}
	_, e := b.Enqueue(req)
	expect(t, e != nil, "foreign source queued")
	unlock := a.Lock()
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	op, e := a.Enqueue(req)
	success(t, e)
	op = waitForJob(t, a, op.ID, "running")
	req.RequestID = uuid.NewString()
	copy, e := a.Enqueue(req)
	success(t, e)
	expect(t, op.ID == copy.ID, "repeated in-flight job")
	for _, act := range []string{"status", "cancel", "retry"} {
		_, e = b.GenerationAction(JobAction{ID: op.ID, Action: act})
		expect(t, e != nil, "cross-account job action")
	}
	_, e = a.GenerationAction(JobAction{ID: op.ID, Action: "cancel"})
	success(t, e)
	waitForJob(t, a, op.ID, "canceled")
	_, e = a.GenerationAction(JobAction{ID: op.ID, Action: "retry"})
	success(t, e)
	next := waitForJob(t, a, op.ID, "running")
	expect(t, next.ClaimEpoch > op.ClaimEpoch, "missing epoch")
	e = store.DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&Course{Record: a.NewRecord()}).Error; e != nil {
			return e
		}
		return finishGenerated(tx, &op, "outdated")
	})
	expect(t, e == context.Canceled, "late commit accepted")
	unlock()
	unlock = nil
	failed := waitForJob(t, a, op.ID, "failed")
	expect(t, strings.Contains(failed.Problem, "个人设置"), failed.Problem)
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Courses) == 0 && len(w.Generations) == 1, "late result saved")
	success(t, a.Remove(d.ID, false))
	_, e = a.GenerationAction(JobAction{ID: op.ID, Action: "status"})
	expect(t, e != nil, "job retained after source deletion")
}

func TestGenerationDeleteKeepsResultAndRestrictsStatus(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "delete@example.invalid")
	d, _ := data(t, a)
	course := Course{Record: a.NewRecord(), DocumentID: d.ID, Title: "保留课程"}
	success(t, store.DB.Create(&course).Error)
	makeJob := func(status string, result string) Generation {
		job := Generation{ID: uuid.NewString(), Owner: a.User, ScopeID: d.ID, TaskType: "course", Status: status, ResultID: result, DedupKey: uuid.NewString(), Payload: []byte(`{}`)}
		success(t, store.DB.Create(&job).Error)
		return job
	}
	running := makeJob("running", "")
	if _, e := a.GenerationAction(JobAction{ID: running.ID, Action: "delete"}); e == nil {
		t.Fatal("running generation was deleted")
	}
	for _, status := range []string{"succeeded", "failed", "canceled"} {
		job := makeJob(status, course.ID)
		_, e := a.GenerationAction(JobAction{ID: job.ID, Action: "delete"})
		success(t, e)
		var missing Generation
		if e := a.Load(job.ID, &missing); e == nil {
			t.Fatal("generation record was retained")
		}
	}
	var kept Course
	success(t, a.Load(course.ID, &kept))
}

func TestGenerationRestart(t *testing.T) {
	dir := t.TempDir()
	store, e := openStore(dir, false)
	success(t, e)
	store.LocalMail = true
	a, token := register(t, store, "restart@example.invalid")
	doc := Document{Record: a.NewRecord(), Status: "ready"}
	success(t, store.DB.Create(&doc).Error)
	payload, _ := json.Marshal(GenerateRequest{Course: Range{DocumentID: doc.ID}})
	insert := func() Generation {
		j := Generation{ID: uuid.NewString(), Owner: a.User, ScopeID: doc.ID, Payload: payload, DedupKey: uuid.NewString(), TaskType: "course"}
		success(t, repository.TaskQueue{DB: store.DB}.Enqueue(a.Context, &j))
		return j
	}
	first := insert()
	_, e = (repository.TaskQueue{DB: store.DB}).Claim(a.Context)
	success(t, e)
	pending := insert()
	store.Close()
	store, e = Open(dir)
	success(t, e)
	defer store.Close()
	a, e = store.Authenticate(context.Background(), token)
	success(t, e)
	interrupted := waitForJob(t, a, first.ID, "failed")
	expect(t, strings.Contains(interrupted.Problem, "中断"), "interrupted job silently billed")
	queued := waitForJob(t, a, pending.ID, "failed")
	expect(t, strings.Contains(queued.Problem, "段落"), "pending job did not resume")
}
func TestGenerationIdempotence(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires protocol fixture")
	}
	store := newTestStore(t)
	a, _ := register(t, store, "ai@example.invalid")
	d, _ := data(t, a)
	success(t, a.Configure(ModelRequest{Model: Model{URL: url, Name: "fixture", Kind: "chat"}, Action: "enable", Key: "sample-key"}))
	gen := func(in GenerateRequest) string {
		in.RequestID = uuid.NewString()
		j, e := a.Enqueue(in)
		success(t, e)
		j = waitForJob(t, a, j.ID, "succeeded")
		duplicate, e := a.Enqueue(in)
		success(t, e)
		expect(t, j.ResultID != "" && duplicate.ResultID == j.ResultID, "result was duplicated")
		return j.ResultID
	}
	id := gen(GenerateRequest{Kind: "course", Course: Range{DocumentID: d.ID}})
	var c Course
	success(t, a.Load(id, &c))
	c.Published = true
	c, e := a.SaveCourse(c)
	success(t, e)
	task := plan(t, a, c)
	in := GenerateRequest{Kind: "paper", Exam: ExamRequest{TaskID: task.ID}}
	p := gen(in)
	expect(t, gen(in) == p, "second paper opened")
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Courses) == 1 && len(w.Papers) == 1 && len(w.Generations) == 3, "unexpected result counts")
	expect(t, w.Papers[0].Questions[0].Correct == nil && w.Papers[0].Questions[0].Quote == "", "answers exposed")
}

func TestPaperRetryKeepsReviewedQuestions(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires protocol fixture")
	}
	store := newTestStore(t)
	a, _ := register(t, store, "resume@example.invalid")
	d, _ := data(t, a)
	configure := func(name string) {
		success(t, a.Configure(ModelRequest{Model: Model{URL: url, Name: name, Kind: "chat"}, Action: "enable", Key: "sample-key"}))
	}
	configure("partial")
	req := ExamRequest{Practice: true, DocumentID: d.ID, Count: 3}
	job, e := a.Enqueue(GenerateRequest{RequestID: uuid.NewString(), Kind: "paper", Exam: req})
	success(t, e)
	failed := waitForJob(t, a, job.ID, "failed")
	expect(t, strings.Contains(failed.Problem, "1/3") && strings.Contains(failed.Problem, "引用与原文"), failed.Problem)
	var draft paperDraft
	success(t, json.Unmarshal(failed.PaperDraft, &draft))
	expect(t, len(draft.Questions) == 1, "missing draft")
	raw, e := json.Marshal(failed)
	success(t, e)
	expect(t, !strings.Contains(string(raw), "PaperDraft"), "draft exposed")
	configure("fixture")
	_, e = a.GenerationAction(JobAction{ID: job.ID, Action: "retry"})
	success(t, e)
	done := waitForJob(t, a, job.ID, "succeeded")
	expect(t, len(done.PaperDraft) == 0, "draft not cleared")
	var paper Paper
	success(t, a.Load(done.ResultID, &paper))
	expect(t, len(paper.Questions) == 3, "incomplete retry")
	kept := false
	for _, q := range paper.Questions {
		if q.ID == draft.Questions[0].ID {
			kept = true
		}
	}
	expect(t, kept, "reviewed question regenerated")
}

func TestPaperFeedbackAndFallback(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires protocol fixture")
	}
	store := newTestStore(t)
	a, _ := register(t, store, "fallback@example.invalid")
	d, _ := data(t, a)
	success(t, a.Configure(ModelRequest{Model: Model{URL: url, Name: "fallback", Kind: "chat"}, Action: "enable", Key: "sample-key"}))
	req := ExamRequest{Practice: true, DocumentID: d.ID, Count: 2, Kinds: []string{"单选", "多选"}}
	p, e := a.NewPaper(req)
	success(t, e)
	expect(t, len(p.Questions) == 2 && p.Questions[0].Kind == "单选" && p.Questions[1].Kind == "单选", "fallback failed")
	req.Kinds = []string{"多选"}
	_, e = a.NewPaper(req)
	expect(t, e != nil && strings.Contains(e.Error(), "多选"), "explicit type ignored")
}

func TestShortPracticeCoverage(t *testing.T) {
	req := ExamRequest{Practice: true, Count: 5, Concepts: []string{"a", "b"}}
	qs := []Question{{Concept: "a"}, {Concept: "a"}, {Concept: "a"}, {Concept: "a"}}
	expect(t, !enoughPractice(req, qs), "missing concept")
	qs[0].Concept = "b"
	expect(t, enoughPractice(req, qs) && !enoughPractice(req, qs[:3]), "wrong practice threshold")
	req.Practice = false
	expect(t, !enoughPractice(req, qs), "short formal exam")
}
