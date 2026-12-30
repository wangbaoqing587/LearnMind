package service

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRestartRecovery(t *testing.T) {
	dir := t.TempDir()
	s, e := Open(dir)
	success(t, e)
	s.LocalMail = true
	a, token := register(t, s, "restart@example.invalid")
	d, _ := data(t, a)
	task := plan(t, a, seed(t, a, d))
	success(t, a.Read(Reading{ID: task.ID, Position: 4, Seconds: 35}))
	paper := testPaper(5, 0, 80)
	paper.Record = a.NewRecord()
	paper.DocumentID = d.ID
	paper.TaskID = task.ID
	success(t, s.DB.Create(&paper).Error)
	success(t, s.DB.Model(&task).Update("status", "open").Error)
	_, e = a.Answer(Submission{ID: paper.ID, Version: 1, Answers: map[string][]int{"1": {0}}})
	success(t, e)
	s.Close()
	s, e = Open(dir)
	success(t, e)
	defer s.Close()
	a, e = s.Authenticate(context.Background(), token)
	success(t, e)
	w, e := a.Snapshot()
	success(t, e)
	expect(t, w.Tasks[0].Position == 4 && w.Tasks[0].Seconds == 35, "position lost")
	p, e := a.NewPaper(ExamRequest{TaskID: task.ID})
	success(t, e)
	expect(t, p.Answers["1"][0] == 0 && p.Version == 2 && p.ID == paper.ID && p.Questions[0].Correct == nil, "resume lost")
	hits, e := a.Search(Inquiry{Text: "条件概率"})
	success(t, e)
	expect(t, len(hits) > 0, "lost index")
}
func TestTokenBudgetIsIndependentOfProfile(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "limit@example.invalid")
	b, _ := register(t, store, "other@example.invalid")
	before, err := a.Snapshot()
	success(t, err)
	limit, negative, unlimited := 10, -1, 0
	success(t, a.UpdateTokenBudget(TokenBudgetRequest{TokenBudget: &limit}))
	for _, invalid := range []*int{nil, &negative} {
		expect(t, a.UpdateTokenBudget(TokenBudgetRequest{TokenBudget: invalid}) != nil, "invalid budget accepted")
	}
	// An older profile form can still hold the previous limit.
	profile := before.Profile
	profile.Nickname = "测试昵称"
	success(t, a.UpdateProfile(profile))
	w, err := a.Snapshot()
	success(t, err)
	expect(t, w.Profile.TokenBudget == limit && w.Profile.Nickname == profile.Nickname, "profile changed budget")
	other, err := b.Snapshot()
	success(t, err)
	expect(t, other.Profile.TokenBudget == 0, "changed another learner's limit")
	success(t, store.DB.Create(&Usage{Record: b.NewRecord(), Tokens: 20}).Error)
	old := Usage{Record: a.NewRecord(), Model: "first", Tokens: 6}
	old.CreatedAt = time.Now().AddDate(-1, 0, 0)
	success(t, store.DB.Create(&old).Error)
	success(t, a.allowed())
	success(t, store.DB.Create(&Usage{Record: a.NewRecord(), Model: "second", Tokens: 4}).Error)
	expect(t, a.allowed() != nil, "limit must include past usage across models")
	success(t, a.UpdateTokenBudget(TokenBudgetRequest{TokenBudget: &unlimited}))
	success(t, a.allowed())
	w, err = a.Snapshot()
	success(t, err)
	expect(t, w.Profile.TokenBudget == 0 && w.Profile.Nickname == profile.Nickname, "reset changed profile")
}

func TestBudgetAndRecovery(t *testing.T) {
	s := newTestStore(t)
	a, _ := register(t, s, "budget@example.invalid")
	d, _ := data(t, a)
	task := plan(t, a, seed(t, a, d))
	limit := 1
	success(t, a.UpdateTokenBudget(TokenBudgetRequest{TokenBudget: &limit}))
	success(t, s.DB.Create(&Usage{Record: a.NewRecord(), Tokens: 5}).Error)
	expect(t, a.allowed() != nil, "budget ignored")
	paper := testPaper(5, 4, 80)
	paper.Record = a.NewRecord()
	paper.DocumentID = d.ID
	paper.TaskID = task.ID
	paper.Status = "grading"
	success(t, s.DB.Create(&paper).Error)
	success(t, s.DB.Model(&task).Update("status", "grading").Error)
	result, e := a.Answer(Submission{ID: paper.ID, Submit: true})
	success(t, e)
	expect(t, result.Passed && result.Right == 4, "quota blocked pending grade")
	success(t, s.DB.Model(&paper).Update("status", "graded").Error)
	var current Task
	success(t, a.Load(task.ID, &current))
	expect(t, current.Status == "completed", "progress missing")
	success(t, a.Remove(d.ID, false))
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Papers) == 1 && w.Papers[0].Score == 80 && w.Papers[0].Questions[0].Quote == "", "history deletion")
}
func TestPersonalDataAndLogout(t *testing.T) {
	s := newTestStore(t)
	a, token := register(t, s, "one@example.invalid")
	b, token2 := register(t, s, "two@example.invalid")
	d, _ := data(t, a)
	success(t, a.ChangePassword("learning123", "new-password", false))
	_, e := s.Authenticate(context.Background(), token)
	expect(t, e != nil, "session still active")
	_, e = s.Authenticate(context.Background(), token2)
	success(t, e)
	result, e := s.Account(context.Background(), Credentials{Action: "login", Email: a.Email, Password: "new-password"}, "test")
	success(t, e)
	a, e = s.Authenticate(context.Background(), result["Token"])
	success(t, e)
	success(t, a.ChangePassword("new-password", "", true))
	_, e = s.Authenticate(context.Background(), result["Token"])
	expect(t, e != nil, "deleted user active")
	var n int64
	s.DB.Model(&Document{}).Where("id=?", d.ID).Count(&n)
	expect(t, n == 0, "source not erased")
	success(t, b.Logout(token2))
	_, e = s.Authenticate(context.Background(), token2)
	expect(t, e != nil, "invalid logout")
}
func TestModelChangeAndCorrection(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires protocol fixture")
	}
	store := newTestStore(t)
	a, _ := register(t, store, "owner@example.invalid")
	b, _ := register(t, store, "other@example.invalid")
	m := ModelRequest{Model: Model{URL: url, Name: "fixture", Kind: "chat"}, Action: "enable", Key: "sample-key"}
	success(t, a.Configure(m))
	m.Key = "incorrect"
	expect(t, a.Configure(m) != nil, "invalid credentials")
	live, e := a.model("chat")
	success(t, e)
	expect(t, live.Enabled, "disabled working config")
	_, e = b.model("chat")
	expect(t, e != nil, "cross-user model")
	w, e := a.Snapshot()
	success(t, e)
	out, e := json.Marshal(w)
	success(t, e)
	expect(t, !strings.Contains(string(out), "sample-key") && !strings.Contains(string(out), "enc:v1:"), "secret visible in profile")
	d, _ := data(t, a)
	task := plan(t, a, seed(t, a, d))
	p := testPaper(5, 3, 80)
	p.Record = a.NewRecord()
	p.DocumentID = d.ID
	p.TaskID = task.ID
	success(t, store.DB.Create(&p).Error)
	success(t, a.grade(&p))
	for i := 3; i < 5; i++ {
		p, e = a.ReviewQuestion(ReviewRequest{ID: p.ID, QuestionID: p.Questions[i].ID, Feedback: "题意有歧义"})
		success(t, e)
	}
	expect(t, p.Score == 100 && p.Passed && len(p.Revisions) == 2, "did not recalc")
	success(t, a.Load(task.ID, &task))
	expect(t, task.Status == "completed", "no completion on rescore")
	m.Action = "delete"
	success(t, a.Configure(m))
	_, e = a.model("chat")
	expect(t, e != nil, "deleted model still active")
}
func TestInvalidPaperAndPracticeCannotComplete(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "practice@example.invalid")
	d, _ := data(t, a)
	task := plan(t, a, seed(t, a, d))
	p := testPaper(5, 5, 80)
	p.Record = a.NewRecord()
	p.DocumentID = d.ID
	p.Practice = true
	success(t, a.grade(&p))
	success(t, a.Load(task.ID, &task))
	expect(t, task.Status == "new", "practice counted")
	p.Record = a.NewRecord()
	p.Practice = false
	p.TaskID = task.ID
	for i := range p.Questions {
		p.Questions[i].Invalid = true
	}
	success(t, a.grade(&p))
	success(t, a.Load(task.ID, &task))
	expect(t, !p.Passed && task.CompletedAt == nil, "empty exam passed")
}
func TestVerificationExpired(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	code, e := s.Account(ctx, Credentials{Email: "timer@example.invalid", Action: "verify"}, "test")
	success(t, e)
	success(t, s.DB.Model(&Verification{}).Where("email=?", "timer@example.invalid").Update("expires", time.Now().Add(-time.Second)).Error)
	_, e = s.Account(ctx, Credentials{Email: "timer@example.invalid", Action: "register", Password: "learning123", Code: code["LocalCode"]}, "test")
	expect(t, e != nil, "accepted expired code")
}

func TestQueueCancellation(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "queued@example.invalid")
	b, _ := register(t, store, "another@example.invalid")
	library, e := a.SaveLibrary(Library{Name: "待处理"})
	success(t, e)
	doc := Document{Record: a.NewRecord(), LibraryID: library.ID, Format: "md", Name: "排队.md", Status: "queued", Original: []byte("first paragraph")}
	unlock := a.Lock()
	err := store.DB.Create(&doc).Error
	foreign := b.CancelImport(doc.ID)
	own := a.CancelImport(doc.ID)
	unlock()
	success(t, err)
	expect(t, foreign != nil, "foreign user canceled import")
	success(t, own)
	success(t, a.Load(doc.ID, &doc))
	expect(t, doc.Status == "canceled", "cancellation missing")
	success(t, a.EditDocument(doc, true))
	d := ready(t, a, doc)
	expect(t, d.Status == "ready" && d.Count == 1, "retry failed")
}
