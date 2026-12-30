package service

import (
	"slices"
	"testing"
	"time"
)

func TestQuestionBankReviewPropagation(t *testing.T) {
	s := newTestStore(t)
	a, _ := register(t, s, "bank@example.invalid")
	d, l := data(t, a)
	task := plan(t, a, seed(t, a, d))
	p := testPaper(5, 3, 80)
	p.Record = a.NewRecord()
	p.DocumentID = d.ID
	p.CourseID = task.CourseID
	p.TaskID = task.ID
	p.Difficulty = "基础"
	for i := range p.Questions {
		q := &p.Questions[i]
		q.Quote = "条件概率"
		shuffle(q)
		if i < 3 {
			p.Answers[q.ID] = q.Correct
		}
	}
	success(t, a.grade(&p))
	drill := ExamRequest{Practice: true, CourseID: task.CourseID, Count: 5, Difficulty: "基础", Reuse: true, Concepts: []string{"1"}}
	view, e := a.NewPaper(drill)
	success(t, e)
	expect(t, len(view.Questions) == 5 && view.Questions[0].VersionID == "" && view.Questions[0].OptionIDs == nil, "version leaked")
	var practice Paper
	success(t, a.Load(view.ID, &practice))
	for _, q := range practice.Questions {
		i := slices.IndexFunc(p.Questions, func(prev Question) bool { return q.VersionID == prev.VersionID })
		expect(t, i >= 0, "changed version")
		original := p.Questions[i]
		expect(t, q.ID != original.ID && q.OptionIDs[q.Correct[0]] == original.OptionIDs[original.Correct[0]], "unstable answer")
		practice.Answers[q.ID] = q.Correct
	}
	success(t, a.grade(&practice))
	for _, i := range []int{3, 4} {
		p.Questions[i].Pending = true
		success(t, a.propagateReview(&p, i, ""))
		_, e = a.NewPaper(drill)
		expect(t, e != nil, "pending question reused")
		p.Questions[i].Pending = false
		p.Questions[i].Invalid = true
		success(t, a.propagateReview(&p, i, "测试停用"))
	}
	var updated Paper
	success(t, a.Load(practice.ID, &updated))
	expect(t, p.Passed && p.Score == 100 && updated.Total == 3 && updated.Score == 100 && len(updated.Revisions) == 2, "failed to propagate invalidation")
	success(t, a.Load(task.ID, &task))
	expect(t, task.Status == "completed", "completed state lost")
	when := *task.CompletedAt
	p.Questions[2].Invalid = true
	success(t, a.propagateReview(&p, 2, "确认无效"))
	success(t, a.Load(task.ID, &task))
	expect(t, task.CompletedAt.Equal(when) && task.CompletedAt.Before(time.Now()), "completion counted twice")
	v, e := a.Import(l.ID, d.Name, "version", []byte("# 条件概率\n新版\n条件概率\n新版资料"), "")
	success(t, e)
	ready(t, a, v)
	_, e = a.NewPaper(ExamRequest{Practice: true, DocumentID: v.ID, Count: 1, Reuse: true, Difficulty: "基础"})
	expect(t, e != nil, "new edition reused old question")
}

func TestUnverifiedQuestionRejected(t *testing.T) {
	q := Question{Prompt: "P(A|B) 的定义", Kind: "单选", Options: []string{"P(A∩B) / P(B)", "P(B)"}, Correct: []int{0}, Source: 2, Quote: "条件概率", Explanation: "依据教材", Concept: "k"}
	valid := func(q Question) bool {
		return validQuestion(q, []string{"k"}, map[int]string{2: "条件概率定义"}, map[string]bool{})
	}
	expect(t, valid(q), "valid question rejected")
	for _, modify := range []func(*Question){
		func(x *Question) { x.Source = 3 }, func(x *Question) { x.Quote = "缺少依据" }, func(x *Question) { x.Correct = []int{2} },
		func(x *Question) { x.Correct = []int{0, 1} }, func(x *Question) { x.Options = []string{"相同", "相同！"} },
		func(x *Question) { x.Kind = "多选" }, func(x *Question) { x.Explanation = "" }, func(x *Question) { x.Concept = "z" },
	} {
		x := q
		modify(&x)
		expect(t, !valid(x), "invalid question accepted", x)
	}
}
