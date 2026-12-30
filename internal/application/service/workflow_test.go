package service

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func expect(t *testing.T, ok bool, args ...any) {
	t.Helper()
	if !ok {
		t.Fatal(args...)
	}
}
func success(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func newTestStore(t *testing.T) *Store {
	t.Helper()
	t.Setenv("SYSTEM_AES_KEY", "")
	s, e := Open(t.TempDir())
	success(t, e)
	t.Cleanup(s.Close)
	s.LocalMail = true
	return s
}
func register(t *testing.T, s *Store, email string) (Session, string) {
	t.Helper()
	ctx := context.Background()
	req := Credentials{Action: "verify", Email: email}
	code, e := s.Account(ctx, req, "test")
	success(t, e)
	req.Action = "register"
	req.Code = code["LocalCode"]
	req.Password = "learning123"
	res, e := s.Account(ctx, req, "test")
	success(t, e)
	_, e = s.Account(ctx, req, "test")
	expect(t, e != nil, "replayed verification")
	u, e := s.Authenticate(ctx, res["Token"])
	success(t, e)
	return u, res["Token"]
}
func ready(t *testing.T, s Session, d Document) Document {
	t.Helper()
	for i := 0; i < 200; i++ {
		var v Document
		success(t, s.Load(d.ID, &v))
		if v.Status == "ready" || v.Status == "failed" {
			return v
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("queue did not finish")
	return d
}
func data(t *testing.T, s Session) (Document, Library) {
	l, e := s.SaveLibrary(Library{Name: "统计学"})
	success(t, e)
	d, e := s.Import(l.ID, "统计.md", "", []byte("# 条件概率\n重复的文本\n条件概率等于联合概率除以条件的概率。\n重复的文本"), "")
	success(t, e)
	d = ready(t, s, d)
	expect(t, d.Status == "ready" && d.Count == 4, d.Status, d.Problem, d.Count)
	return d, l
}
func seed(t *testing.T, s Session, d Document) Course {
	c := Course{Record: s.NewRecord(), DocumentID: d.ID, Title: "概率入门", Goal: "理解概率", Start: 1, End: 4, Chapters: []Chapter{{Title: "条件概率", Start: 1, End: 4, Minutes: 60}}}
	for i := 1; i <= 4; i++ {
		k := Concept{ID: fmt.Sprint(i), Source: i, Name: fmt.Sprint(i)}
		if i > 1 {
			k.Requires = []string{fmt.Sprint(i - 1)}
		}
		c.Chapters[0].Concepts = append(c.Chapters[0].Concepts, k)
	}
	success(t, s.DB.Create(&c).Error)
	c.Published = true
	c, e := s.SaveCourse(c)
	success(t, e)
	return c
}
func plan(t *testing.T, s Session, c Course) Task {
	req := ScheduleInput{CourseID: c.ID, Minutes: 30}
	p, e := s.PreviewPlan(req)
	success(t, e)
	expect(t, len(p.Tasks) == 2, "expected two days")
	req.Minutes = 15
	p, e = s.PreviewPlan(req)
	success(t, e)
	expect(t, len(p.Tasks) == 4, "expected four days")
	req.ID = p.Plan.ID
	req.Stamp = p.Plan.Stamp
	changed := req
	changed.Minutes++
	changed.Date = p.Tasks[0].Date
	_, e = s.ConfirmPlan(changed)
	expect(t, e != nil, "accepted unconfirmed changes")
	req.Date = p.Tasks[0].Date
	_, e = s.ConfirmPlan(req)
	success(t, e)
	_, e = s.ConfirmPlan(req)
	success(t, e)
	w, e := s.Snapshot()
	success(t, e)
	expect(t, len(w.Tasks) == 4 && len(w.Plans) == 1, "duplicate plan")
	return w.Tasks[0]
}
func TestAssistantDocumentSelection(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "a@example.com")
	b, _ := register(t, store, "b@example.com")
	first, l := data(t, a)
	foreign, _ := data(t, b)
	add := func(name string) Document {
		d, err := a.Import(l.ID, name+".md", "", []byte("条件概率 "+name), "")
		success(t, err)
		return ready(t, a, d)
	}
	second := add("第二份")
	add("排除")
	ids := []string{second.ID, first.ID}
	hits, err := a.Search(Inquiry{DocumentIDs: ids, Text: "条件概率"})
	success(t, err)
	seen := map[string]bool{}
	for _, hit := range hits {
		seen[hit.DocumentID] = true
	}
	expect(t, len(seen) == 2 && seen[first.ID] && seen[second.ID], hits)
	for _, invalid := range [][]string{{}, {first.ID, foreign.ID}} {
		_, err = a.Search(Inquiry{DocumentIDs: invalid, Text: "条件概率"})
		expect(t, err != nil, "invalid selection")
	}
	msg, err := a.Ask(Inquiry{DocumentIDs: ids, Text: "不存在的关键词"}, func(string) {})
	success(t, err)
	other, err := a.Ask(Inquiry{DocumentIDs: []string{first.ID, second.ID}, Text: "不存在的关键词"}, func(string) {})
	success(t, err)
	expect(t, msg.Scope == other.Scope && msg.Scope != "//", msg.Scope)
}

func TestPrivateLibraryAndAccount(t *testing.T) {
	store := newTestStore(t)
	a, token := register(t, store, "a@example.com")
	b, _ := register(t, store, "b@example.com")
	d, l := data(t, a)
	_, e := b.Passages(d.ID, 0, 0)
	expect(t, errors.Is(e, Missing), e)
	expect(t, b.Remove(d.ID, false) != nil, "foreign delete")
	_, e = b.Import(l.ID, "b.md", "", []byte("hello"), "")
	expect(t, e != nil, "foreign upload")
	hits, e := b.Search(Inquiry{Text: "条件概率"})
	success(t, e)
	expect(t, len(hits) == 0, hits)
	hits, e = a.Search(Inquiry{Text: "条件概率"})
	success(t, e)
	expect(t, len(hits) > 0, "no search results")
	hits, e = a.Search(Inquiry{Text: "解释", DocumentID: d.ID, Position: 4, Selection: "重复的文本"})
	success(t, e)
	expect(t, len(hits) == 1 && hits[0].Number == 4, hits)
	_, e = a.Import(l.ID, "abc.md", "", d.Original, "")
	expect(t, e != nil, "duplicate")
	v, e := a.Import(l.ID, d.Name, "version", []byte("新版正文"), "")
	success(t, e)
	expect(t, v.Version == 2 && v.Family == d.Family && v.ID != d.ID, v)
	expect(t, ready(t, a, v).Status == "ready", "version not ready")
	old, e := a.Passages(d.ID, 0, 0)
	success(t, e)
	expect(t, len(old) == 4, "lost old version")
	req := Credentials{Action: "forgot", Email: a.Email}
	code, e := store.Account(a.Context, req, "test")
	success(t, e)
	req.Action = "reset"
	req.Code = code["LocalCode"]
	req.Password = "strongpassword"
	_, e = store.Account(a.Context, req, "test")
	success(t, e)
	_, e = store.Authenticate(a.Context, token)
	expect(t, e != nil, "old session")
	_, e = store.Account(a.Context, req, "test")
	expect(t, e != nil, "replayed reset")
}
func TestFormatsAndDeletion(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "reader@example.com")
	d, l := data(t, a)
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	entry, e := zw.Create("word/document.xml")
	success(t, e)
	fmt.Fprint(entry, "<document><p><t>第一段</t></p><p><t>第二段</t></p></document>")
	success(t, zw.Close())
	for _, f := range []struct {
		name  string
		b     []byte
		pages string
		count int
	}{
		{"test.docx", archive.Bytes(), "", 2}, {"text.txt", []byte("第一段\n第二段"), "", 2}, {"pdf.pdf", []byte("%PDF-1.7"), `["正文","重复","重复"]`, 3}, {"bad.docx", []byte("broken"), "", 0}} {
		item, e := a.Import(l.ID, f.name, "", f.b, f.pages)
		success(t, e)
		v := ready(t, a, item)
		expect(t, v.Count == f.count && (v.Status == "ready") == (f.count > 0), v.Name, v.Count, v.Status)
		if v.Format == "pdf" {
			p, e := a.Passages(v.ID, 3, 3)
			success(t, e)
			expect(t, p[0].Page == 3, "wrong pdf page")
		}
	}
	task := plan(t, a, seed(t, a, d))
	success(t, a.Read(Reading{ID: task.ID, Position: 4, Seconds: 30}))
	success(t, a.Mark(Annotation{TaskID: task.ID, Position: 4, Kind: "笔记", Note: "复习"}))
	var r Task
	success(t, a.Load(task.ID, &r))
	expect(t, r.Position == 4 && r.Status == "learning", "did not resume")
	success(t, a.Remove(l.ID, true))
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Libraries)+len(w.Documents)+len(w.Marks) == 0, "stale source")
	expect(t, a.Read(Reading{ID: task.ID, Position: 1}) != nil, "deleted source readable")
	hits, e := a.Search(Inquiry{Text: "重复"})
	success(t, e)
	expect(t, len(hits) == 0, "index remains")
}
func TestDependenciesAndRanges(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "author@example.com")
	d, _ := data(t, a)
	c := seed(t, a, d)
	ks := c.Chapters[0].Concepts
	ks[0].Requires = []string{"4"}
	expect(t, checkCourse(c) != nil, "cycle")
	ks[0].Requires = nil
	ks[1].Source = 5
	expect(t, checkCourse(c) != nil, "source escaped")
	ks[1].Source = 2
	c.Chapters[0].Concepts = nil
	expect(t, checkCourse(c) != nil, "no knowledge")
}
func testPaper(n, right, threshold int) Paper {
	p := Paper{Answers: map[string][]int{}, Threshold: threshold, Version: 1, Attempt: 1, Concepts: []string{"1"}, Status: "open"}
	for i := 0; i < n; i++ {
		id := fmt.Sprint(i)
		p.Questions = append(p.Questions, Question{ID: id, Kind: "单选", Prompt: id, Options: []string{"正", "误"}, Correct: []int{0}, Concept: "1", Explanation: "解析", Source: 3, Quote: "原文"})
		if i < right {
			p.Answers[id] = []int{0}
		}
	}
	return p
}
func TestScoreRules(t *testing.T) {
	for _, v := range []struct {
		n, right, line int
		pass           bool
	}{{100, 79, 80, false}, {100, 80, 80, true}, {3, 2, 67, false}, {0, 0, 80, false}, {5, 5, 100, true}} {
		p := testPaper(v.n, v.right, v.line)
		score(&p)
		expect(t, p.Passed == v.pass, p.Score)
	}
	p := testPaper(5, 3, 80)
	p.Questions[3].Invalid = true
	p.Questions[4].Invalid = true
	score(&p)
	expect(t, p.Passed && p.Score == 100, "invalid question")
	p.Concepts = append(p.Concepts, "2")
	score(&p)
	expect(t, !p.Passed, "incomplete coverage")
	q := Question{Kind: "多选", Options: []string{"a", "b", "c"}}
	for _, a := range [][]int{{1, 1}, {-1}, {3}} {
		expect(t, !validChoices(q, a), "invalid choices")
	}
}
func TestConcurrentSubmissionAndRemediation(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "exam@example.com")
	b, _ := register(t, store, "other@example.com")
	d, _ := data(t, a)
	tsk := plan(t, a, seed(t, a, d))
	for attempt := 1; attempt <= 2; attempt++ {
		p := testPaper(5, attempt+2, 80)
		p.Attempt = attempt
		p.Record = a.NewRecord()
		p.DocumentID = d.ID
		p.TaskID = tsk.ID
		success(t, a.DB.Create(&p).Error)
		success(t, a.DB.Model(&tsk).Update("status", "open").Error)
		w, e := a.Snapshot()
		success(t, e)
		view := w.Papers[len(w.Papers)-1]
		expect(t, view.Questions[0].Correct == nil && view.Questions[0].Quote == "", "leaked answer")
		in := Submission{ID: p.ID, Answers: p.Answers, Version: 1}
		_, e = b.Answer(in)
		expect(t, e != nil, "foreign paper")
		_, e = a.Answer(in)
		success(t, e)
		_, e = a.Answer(in)
		expect(t, e != nil, "stale save")
		in.Version = 2
		in.Submit = true
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r, e := a.Answer(in)
				if e != nil || r.Status != "graded" || r.Passed != (attempt == 2) {
					t.Errorf("grade %s %v %v", r.Status, r.Passed, e)
				}
			}()
		}
		wg.Wait()
		success(t, a.Load(tsk.ID, &tsk))
		if attempt == 1 {
			expect(t, tsk.Status == "remedial" && !tsk.Reviewed, tsk.Status)
			_, e = a.NewPaper(ExamRequest{TaskID: tsk.ID})
			expect(t, e != nil, "premature retest")
			success(t, a.Read(Reading{ID: tsk.ID, Position: 3, Review: true}))
		} else {
			expect(t, tsk.Status == "completed" && tsk.CompletedAt != nil, "no completion")
		}
	}
	w, e := a.Snapshot()
	success(t, e)
	expect(t, len(w.Papers) == 2, "duplicate record")
}
func TestModelAndDialogIntegration(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires local model fixture")
	}
	store := newTestStore(t)
	a, _ := register(t, store, "llm@example.com")
	for _, kind := range []string{"chat", "embedding", "rerank"} {
		m := ModelRequest{Model: Model{URL: url, Name: "fixture", Kind: kind}, Action: "enable", Key: "sample-key"}
		success(t, a.Configure(m))
		stored, e := a.model(kind)
		success(t, e)
		expect(t, stored.Secret != "sample-key", "plaintext key")
	}
	d, _ := data(t, a)
	draft, e := a.Draft(Range{DocumentID: d.ID, Start: 1, End: d.Count})
	success(t, e)
	draft.Published = true
	c, e := a.SaveCourse(draft)
	success(t, e)
	task := plan(t, a, c)
	var answer strings.Builder
	msg, e := a.Ask(Inquiry{Text: "条件概率", TaskID: task.ID}, func(text string) { answer.WriteString(text) })
	success(t, e)
	expect(t, len(msg.Sources) > 0 && strings.Contains(answer.String(), "[1]"), answer.String())
	exam, e := a.NewPaper(ExamRequest{TaskID: task.ID})
	success(t, e)
	expect(t, len(exam.Questions) == 5 && exam.Questions[0].Correct == nil, "bad exam")
	_, e = a.Ask(Inquiry{TaskID: task.ID, Text: "测试"}, func(string) {})
	expect(t, e != nil, "assistant during exam")
}
