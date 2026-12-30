package service

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"
)

type ExamRequest struct {
	Reuse                                    bool
	TaskID, CourseID, DocumentID, Difficulty string
	Practice                                 bool
	Count, Chapter                           int
	Kinds                                    []string
	Concepts                                 []string
}

func normalized(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}
func validChoices(q Question, a []int) bool {
	if q.Kind != "多选" && len(a) > 1 {
		return false
	}
	seen := map[int]bool{}
	for _, i := range a {
		if i < 0 || i >= len(q.Options) || seen[i] {
			return false
		}
		seen[i] = true
	}
	return true
}
func validQuestion(q Question, concepts []string, parts map[int]string, seen map[string]bool) bool {
	return rejection(q, concepts, parts, seen) == ""
}
func rejection(q Question, concepts []string, parts map[int]string, seen map[string]bool) string {
	switch {
	case !slices.Contains(concepts, q.Concept):
		return "考点编号不匹配"
	case normalized(q.Prompt) == "" || strings.TrimSpace(q.Explanation) == "":
		return "题干或解析为空"
	case seen[normalized(q.Prompt)]:
		return "题干重复"
	case strings.TrimSpace(q.Quote) == "" || !strings.Contains(parts[q.Source], q.Quote):
		return "引用与原文段落不符"
	case len(q.Options) < 2 || len(q.Options) > 8 || q.Kind == "判断" && len(q.Options) != 2:
		return "选项数量不符"
	case len(q.Correct) == 0 || !validChoices(q, q.Correct) || q.Kind == "多选" && len(q.Correct) < 2:
		return "正确答案数量或下标无效"
	}
	unique := map[string]bool{}
	for _, o := range q.Options {
		key := normalized(o)
		if key == "" || unique[key] {
			return "选项为空或重复"
		}
		unique[key] = true
	}
	return ""
}

type paperDraft struct {
	Difficulty string
	Revision   int
	Questions  []Question
}

// Keep only reviewed new questions. Bank items must be selected again in case
// their grading or review status changed before a manual retry.
func (s Session) savePaperDraft(job *Generation, draft paperDraft) error {
	raw, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	res := s.Scope().Model(&Generation{}).Where("id=? AND claim_epoch=? AND status='running'", job.ID, job.ClaimEpoch).UpdateColumn("paper_draft", raw)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return Missing
	}
	return nil
}

func enoughPractice(req ExamRequest, questions []Question) bool {
	if !req.Practice || len(questions)*5 < req.Count*4 {
		return false
	}
	for _, id := range req.Concepts {
		if !slices.ContainsFunc(questions, func(q Question) bool { return q.Concept == id }) {
			return false
		}
	}
	return true
}

func shuffle(q *Question) {
	perm := rand.Perm(len(q.Options))
	if q.VersionID == "" {
		q.VersionID = uuid.NewString()
	}
	if len(q.OptionIDs) != len(q.Options) {
		q.OptionIDs = make([]string, len(q.Options))
		for i := range q.OptionIDs {
			q.OptionIDs[i] = uuid.NewString()
		}
	}
	var ids []string
	var opts []string
	var correct []int
	for i, j := range perm {
		opts = append(opts, q.Options[j])
		ids = append(ids, q.OptionIDs[j])
		if slices.Contains(q.Correct, j) {
			correct = append(correct, i)
		}
	}
	q.Options = opts
	q.OptionIDs = ids
	q.Correct = correct
	q.ID = uuid.NewString()
	q.Invalid = false
	q.Pending = false
	q.Feedback = ""
	q.Favorite = false
}
func (s Session) NewPaper(req ExamRequest) (Paper, error) {
	defer s.Lock()()
	return s.newPaper(req, nil)
}
func (s Session) newPaper(req ExamRequest, job *Generation) (Paper, error) {
	var task Task
	var c Course
	var paper Paper
	if !req.Practice {
		if e := s.Load(req.TaskID, &task); e != nil {
			return paper, e
		}
		if task.Status == "open" || task.Status == "grading" {
			e := s.Scope().Where("task_id=? AND practice=false AND status IN ?", task.ID, []string{"open", "grading"}).First(&paper).Error
			if e == nil {
				e = finishGenerated(s.DB.WithContext(s.Context), job, paper.ID)
			}
			return paper.Public(), e
		}
		if task.Status == "completed" || task.Status == "remedial" && !task.Reviewed {
			return paper, Problem("任务已完成或仍需补习")
		}
		req.CourseID = task.CourseID
		req.Concepts = task.Concepts
		req.Chapter = task.Chapter
		req.Count = max(5, len(task.Concepts))
		req.Kinds = []string{"单选", "多选", "判断"}
	}
	var d Document
	first, last := 1, 0
	conceptNames := map[string]string{}
	if req.CourseID != "" {
		if e := s.Load(req.CourseID, &c); e != nil {
			return paper, e
		}
		if !c.Published || req.Chapter >= len(c.Chapters) || req.Chapter < 0 {
			return paper, Missing
		}
		ch := c.Chapters[req.Chapter]
		req.DocumentID = c.DocumentID
		first, last = ch.Start, ch.End
		if !req.Practice || req.Difficulty == "" {
			req.Difficulty = ch.Difficulty
		}
		for _, k := range ch.Concepts {
			conceptNames[k.ID] = k.Name
		}
		if len(req.Concepts) == 0 {
			for _, k := range ch.Concepts {
				req.Concepts = append(req.Concepts, k.ID)
			}
		}
	} else {
		req.Concepts = []string{"document"}
		conceptNames["document"] = "文档综合"
	}
	for _, id := range req.Concepts {
		if conceptNames[id] == "" {
			return paper, Missing
		}
	}
	if e := s.Load(req.DocumentID, &d); e != nil {
		return paper, e
	}
	parts, e := s.Passages(d.ID, first, last)
	if e != nil {
		return paper, e
	}
	if len(req.Concepts) > req.Count || req.Count < 1 || req.Count > 100 {
		return paper, Problem("题数须覆盖所有考点，最多 100 题")
	}
	if len(req.Kinds) == 0 {
		req.Kinds = []string{"单选"}
	}
	for _, k := range req.Kinds {
		if k != "单选" && k != "判断" && k != "多选" {
			return paper, Problem("题型无效")
		}
	}
	var previous []Paper
	if e = s.Scope().Where("document_id=?", d.ID).Find(&previous).Error; e != nil {
		return paper, e
	}
	paper = Paper{Record: s.NewRecord(), TaskID: task.ID, CourseID: c.ID, DocumentID: d.ID, Title: d.Name, Practice: req.Practice, Status: "open", Threshold: 80, Attempt: 1, Version: 1, Difficulty: req.Difficulty, Concepts: req.Concepts, Answers: map[string][]int{}}
	if c.ID != "" {
		paper.Title = c.Chapters[req.Chapter].Title
	}
	seen := map[string]bool{}
	var avoid []string
	for _, p := range previous {
		if task.ID != "" && p.TaskID == task.ID {
			paper.Attempt++
			paper.Threshold = p.Threshold
			paper.Difficulty = p.Difficulty
		}
		for _, q := range p.Questions {
			if q.Invalid || q.Pending || p.Status != "graded" || !req.Practice || !req.Reuse {
				seen[normalized(q.Prompt)] = true
				if len(avoid) < 50 {
					avoid = append(avoid, q.Prompt)
				}
			}
		}
	}
	source := map[int]string{}
	for _, p := range parts {
		source[p.Number] = p.Text
	}
	type slot struct{ Concept, Name, Kind string }
	var slots []slot
	for i := 0; i < req.Count; i++ {
		id := req.Concepts[i%len(req.Concepts)]
		slots = append(slots, slot{id, conceptNames[id], req.Kinds[i%len(req.Kinds)]})
	}
	// The private item bank is backed by immutable, graded paper snapshots.
	// Formal attempts always get unseen questions. Learners can elect to drill
	// verified items from the exact document revision, chapter and difficulty.
	if req.Practice && req.Reuse {
		for _, old := range previous {
			if old.Status != "graded" || old.CourseID != paper.CourseID || old.Difficulty != paper.Difficulty {
				continue
			}
			for _, q := range old.Questions {
				if q.VersionID == "" || q.Pending || q.Invalid || !validQuestion(q, req.Concepts, source, seen) {
					continue
				}
				idx := slices.IndexFunc(slots, func(k slot) bool { return k.Kind == q.Kind && k.Concept == q.Concept })
				if idx < 0 {
					continue
				}
				slots = slices.Delete(slots, idx, idx+1)
				seen[normalized(q.Prompt)] = true
				avoid = append(avoid, q.Prompt)
				shuffle(&q)
				paper.Questions = append(paper.Questions, q)
			}
		}
	}
	findSlot := func(q Question) int {
		return slices.IndexFunc(slots, func(k slot) bool { return q.Kind == k.Kind && q.Concept == k.Concept })
	}
	draft := paperDraft{Difficulty: paper.Difficulty, Revision: c.Revision}
	var saved paperDraft
	if job != nil && json.Unmarshal(job.PaperDraft, &saved) == nil && saved.Difficulty == paper.Difficulty && saved.Revision == c.Revision {
		for _, q := range saved.Questions {
			idx := findSlot(q)
			// A previous round may have filled a multiple-choice slot with a single-choice question.
			if idx < 0 && q.Kind == "单选" && slices.Contains(req.Kinds, "单选") {
				idx = slices.IndexFunc(slots, func(k slot) bool { return k.Concept == q.Concept && k.Kind == "多选" })
			}
			if idx < 0 || !validQuestion(q, req.Concepts, source, seen) {
				continue
			}
			slots = slices.Delete(slots, idx, idx+1)
			seen[normalized(q.Prompt)] = true
			avoid = append(avoid, q.Prompt)
			draft.Questions = append(draft.Questions, q)
			paper.Questions = append(paper.Questions, q)
		}
	}
	var reasons []string
	reject := func(reason string) {
		if !slices.Contains(reasons, reason) {
			reasons = append(reasons, reason)
		}
	}
	for tries := 0; tries < 4 && len(slots) > 0; tries++ {
		if tries == 2 && slices.Contains(req.Kinds, "单选") {
			for i := range slots {
				if slots[i].Kind == "多选" {
					slots[i].Kind = "单选"
				}
			}
		}
		before := len(slots)
		var result struct{ Questions []Question }
		e = s.generate("生成试题", `根据 Feedback 纠正前几轮的问题，只按 Slots 指定的题型、考点编号和数量出题。题干独立，不得用“以上都对”、选项编号或含糊措辞，不重复或近似改写 Avoid 中的题。Correct 为从 0 开始的选项下标，多选至少两项。Quote 必须逐字摘录 Source 编号的正文。没有依据不要编造。仅返回 {"Questions":[{"Kind":"单选","Prompt":"题干","Options":["选项一","选项二"],"Correct":[1],"Concept":"k1","Source":1,"Quote":"原文","Explanation":"答案依据与解析"}]}`, map[string]any{"Slots": slots, "Feedback": reasons, "Difficulty": paper.Difficulty, "Avoid": avoid, "Text": evidence(parts)}, &result)
		if e != nil {
			return Paper{}, e
		}
		var candidates []Question
		for _, q := range result.Questions {
			if reason := rejection(q, req.Concepts, source, seen); reason != "" {
				reject(reason)
			} else if findSlot(q) < 0 {
				reject("题型与待补考点不匹配")
			} else {
				q.VersionID = ""
				q.OptionIDs = nil
				q.ID = ""
				q.Feedback = ""
				q.Pending, q.Invalid, q.Favorite = false, false, false
				candidates = append(candidates, q)
			}
		}
		if len(result.Questions) == 0 {
			reject("模型未返回题目")
		}
		if len(candidates) == 0 {
			continue
		}
		var check struct{ Invalid *[]int }
		e = s.generate("校验试题", `复核候选题。逐题核对原句、答案下标（从0起）和解析。列出无依据、错误、含歧义、同义重复或与 Avoid 近似的题目下标。仅返回 {"Invalid":[]}，下标从0开始。`, map[string]any{"Candidates": candidates, "Avoid": avoid}, &check)
		if e != nil {
			return Paper{}, e
		}
		if check.Invalid == nil || slices.ContainsFunc(*check.Invalid, func(i int) bool { return i < 0 || i >= len(candidates) }) {
			reject("复核结果格式无效")
			continue
		}
		for i, q := range candidates {
			if slices.Contains(*check.Invalid, i) {
				reject("模型复核未通过，请核对依据、答案和歧义")
				continue
			}
			if seen[normalized(q.Prompt)] {
				reject("题干重复")
				continue
			}
			idx := findSlot(q)
			if idx < 0 {
				reject("题型与待补考点不匹配")
				continue
			}
			slots = slices.Delete(slots, idx, idx+1)
			seen[normalized(q.Prompt)] = true
			avoid = append(avoid, q.Prompt)
			shuffle(&q)
			draft.Questions = append(draft.Questions, q)
			paper.Questions = append(paper.Questions, q)
		}
		if len(slots) > 0 && len(result.Questions) < before {
			reject("返回题数不足")
		}
		if job != nil && len(slots) > 0 && len(slots) < before {
			if err := s.savePaperDraft(job, draft); err != nil {
				return Paper{}, err
			}
		}
	}
	if len(slots) > 0 && !enoughPractice(req, paper.Questions) {
		return Paper{}, Problem(fmt.Sprintf("4 轮后已通过 %d/%d 题，仍缺 %s 的%s题。组卷中遇到的问题：%s。请检查资料或调整模型后重试", len(paper.Questions), req.Count, slots[0].Name, slots[0].Kind, strings.Join(reasons, "、")))
	}
	rand.Shuffle(len(paper.Questions), func(i, j int) { paper.Questions[i], paper.Questions[j] = paper.Questions[j], paper.Questions[i] })
	e = s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		if err := finishGenerated(tx, job, paper.ID); err != nil {
			return err
		}
		if err := tx.Create(&paper).Error; err != nil {
			return err
		}
		if !paper.Practice {
			return tx.Model(&task).Updates(map[string]any{"status": "open", "reviewed": false}).Error
		}
		return nil
	})
	return paper.Public(), e
}

type Submission struct {
	ID      string
	Version int
	Answers map[string][]int
	Submit  bool
}

// Answer is independent of the long session lock held by model requests.
// A transaction on the store's single SQLite connection serializes the
// version check, answer write and (on submission) task transition.
func (s Session) Answer(in Submission) (Paper, error) {
	db := s.DB.WithContext(s.Context)
	var p Paper
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := s.loadFrom(tx, in.ID, &p); err != nil {
			return err
		}
		switch p.Status {
		case "graded", "grading":
			return nil
		case "open":
		default:
			return Missing
		}
		if in.Version != p.Version {
			return Problem("作答已在其他窗口更新，请刷新后继续")
		}
		if in.Answers == nil {
			return Problem("缺失作答数据")
		}
		p.Answers = make(map[string][]int, len(in.Answers))
		for id, a := range in.Answers {
			idx := slices.IndexFunc(p.Questions, func(q Question) bool { return q.ID == id })
			if idx < 0 || !validChoices(p.Questions[idx], a) {
				return Problem("无效作答")
			}
			p.Answers[id] = slices.Clone(a)
			slices.Sort(p.Answers[id])
		}
		p.Version++
		if !in.Submit {
			return tx.Model(&p).Select("Answers", "Version").Updates(&p).Error
		}
		now := time.Now()
		p.SubmittedAt = &now
		p.Status = "grading"
		if err := tx.Save(&p).Error; err != nil || p.Practice {
			return err
		}
		return tx.Model(&Task{}).Where("owner=? AND id=?", s.User, p.TaskID).Update("status", "grading").Error
	})
	if err != nil {
		return Paper{}, err
	}
	if p.Status != "grading" {
		return p.Public(), nil
	}
	// Keep the durable grading checkpoint. Read again inside the scoring
	// transaction so a retry cannot grade a stale copy or advance a task twice.
	var current Paper
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := s.loadFrom(tx, in.ID, &current); err != nil {
			return err
		}
		switch current.Status {
		case "graded":
			return nil
		case "grading":
			return s.gradeInTransaction(tx, &current)
		default:
			return Missing
		}
	})
	if err != nil {
		return Paper{}, err
	}
	return current, nil
}

func score(p *Paper) bool {
	p.Right = 0
	p.Total = 0
	p.Score = 0
	covered := map[string]bool{}
	for _, q := range p.Questions {
		if q.Invalid {
			continue
		}
		p.Total++
		covered[q.Concept] = true
		if slices.Equal(p.Answers[q.ID], q.Correct) {
			p.Right++
		}
	}
	valid := p.Total > 0
	for _, k := range p.Concepts {
		valid = valid && covered[k]
	}
	if p.Total > 0 {
		p.Score = 100 * float64(p.Right) / float64(p.Total)
	}
	p.Passed = valid && 100*p.Right >= p.Threshold*p.Total
	return valid
}
func (s Session) grade(p *Paper) error {
	return s.DB.Transaction(func(tx *gorm.DB) error { return s.gradeInTransaction(tx, p) })
}
func (s Session) gradeInTransaction(tx *gorm.DB, p *Paper) error {
	covered := score(p)
	p.Status = "graded"
	if e := tx.Save(p).Error; e != nil {
		return e
	}
	if p.Practice {
		return nil
	}
	var task Task
	if e := tx.Where("owner=? AND id=?", s.User, p.TaskID).First(&task).Error; e != nil {
		return e
	}
	if task.Status == "completed" {
		return nil
	}
	if p.Passed {
		// A previous attempt may pass on review while the learner is already retesting.
		if task.Status == "open" {
			if e := tx.Model(&Paper{}).Where("owner=? AND task_id=? AND status='open'", s.User, p.TaskID).Update("status", "unavailable").Error; e != nil {
				return e
			}
		}
		now := time.Now()
		task.CompletedAt = &now
		task.Status = "completed"
	} else {
		if task.Status == "open" || p.Attempt < latestAttempt(tx, p.TaskID) {
			return nil
		}
		task.Status = "remedial"
		task.Reviewed = !covered
	}
	return tx.Save(&task).Error
}
func latestAttempt(tx *gorm.DB, task string) int {
	var v int
	tx.Model(&Paper{}).Select("max(attempt)").Where("task_id=?", task).Scan(&v)
	return v
}

type ReviewRequest struct {
	ID, QuestionID, Feedback string
	Favorite                 bool
}

func (s Session) ReviewQuestion(in ReviewRequest) (Paper, error) {
	defer s.Lock()()
	var p Paper
	if e := s.Load(in.ID, &p); e != nil {
		return p, e
	}
	if p.Status != "graded" {
		return Paper{}, Problem("交卷评分后才可复核")
	}
	i := slices.IndexFunc(p.Questions, func(q Question) bool { return q.ID == in.QuestionID })
	if i < 0 {
		return Paper{}, Missing
	}
	q := &p.Questions[i]
	if in.Feedback == "" {
		q.Favorite = in.Favorite
		return p, s.DB.Save(&p).Error
	}
	if q.Invalid {
		return p, nil
	}
	parts, e := s.Passages(p.DocumentID, q.Source, q.Source)
	if e != nil || len(parts) != 1 {
		return p, Missing
	}
	q.Pending = true
	q.Feedback = in.Feedback
	if e = s.propagateReview(&p, i, ""); e != nil {
		return p, e
	}
	var result struct {
		Valid  *bool
		Reason string
	}
	clean := *q
	clean.Feedback = ""
	e = s.generate("纠错复核", `仅根据证据独立求解并验证是否存在歧义。Correct 表示从0开始的选项下标，无法确定时 Valid 为 null。返回 {"Valid":true,"Reason":"依据"}`, map[string]any{"Question": clean, "Text": parts[0].Text}, &result)
	if e != nil {
		return p, e
	}
	if result.Valid == nil || result.Reason == "" {
		return p, Problem("依据不足，保留成绩，稍后可再次复核")
	}
	q.Pending = false
	q.Invalid = !*result.Valid
	e = s.propagateReview(&p, i, result.Reason)
	return p, e
}

// A question version survives shuffling. Mark all its snapshots together so
// that a pending or retired version never re-enters a practice paper.
func (s Session) propagateReview(p *Paper, index int, reason string) error {
	q := p.Questions[index]
	return s.DB.Transaction(func(tx *gorm.DB) error {
		var related []Paper
		if q.VersionID != "" {
			if e := tx.Where("owner=? AND document_id=? AND id<>?", s.User, p.DocumentID, p.ID).Find(&related).Error; e != nil {
				return e
			}
		}
		records := []*Paper{p}
		for i := range related {
			other := &related[i]
			found := false
			for j := range other.Questions {
				x := &other.Questions[j]
				if x.VersionID == q.VersionID {
					x.Invalid = q.Invalid
					x.Pending = q.Pending
					found = true
				}
			}
			if found {
				records = append(records, other)
			}
		}
		now := time.Now()
		for _, affected := range records {
			if reason != "" && affected.Status == "graded" {
				affected.Revisions = append(affected.Revisions, Revision{now, affected.Score, reason, affected.Passed})
				affected.Version++
				if q.Invalid {
					if e := s.gradeInTransaction(tx, affected); e != nil {
						return e
					}
					continue
				}
			}
			if e := tx.Save(affected).Error; e != nil {
				return e
			}
		}
		return nil
	})
}
