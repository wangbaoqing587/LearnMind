package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"gorm.io/gorm"
	"slices"
	"strings"
	"time"
)

func redactDeleted(tx *gorm.DB, owner string, ids []string) error {
	var conversations []Conversation
	if e := tx.Where("owner=?", owner).Find(&conversations).Error; e != nil {
		return e
	}
	for _, c := range conversations {
		touched := false
		for i, r := range c.Sources {
			if slices.Contains(ids, r.DocumentID) {
				c.Sources[i] = Reference{Name: "来源已删除"}
				touched = true
			}
		}
		if touched {
			c.Topic = ""
			c.Answer = "来源已删除"
			c.Question = "此对话关联的资料已删除"
			if e := tx.Save(&c).Error; e != nil {
				return e
			}
		}
	}
	var papers []Paper
	if e := tx.Where("owner=? AND document_id IN ?", owner, ids).Find(&papers).Error; e != nil {
		return e
	}
	for _, p := range papers {
		for i := range p.Questions {
			p.Questions[i].Quote = ""
			p.Questions[i].Explanation = "来源已删除"
		}
		if p.Status == "open" {
			p.Status = "unavailable"
		}
		if e := tx.Save(&p).Error; e != nil {
			return e
		}
	}
	tasks := tx.Model(&Task{}).Select("id").Where("owner=? AND course_id IN (?)", owner, tx.Model(&Course{}).Select("id").Where("owner=? AND document_id IN ?", owner, ids))
	return tx.Where("owner=? AND task_id IN (?)", owner, tasks).Delete(&Annotation{}).Error
}
func checkCourse(c Course) error {
	if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Goal) == "" || len(c.Chapters) == 0 {
		return Problem("请填写课程名、学习目标和章节")
	}
	nodes := map[string]Concept{}
	for _, ch := range c.Chapters {
		if ch.Start < c.Start || ch.End > c.End || ch.Start > ch.End || ch.Title == "" || len(ch.Concepts) == 0 || ch.Minutes < 1 || ch.Minutes > 10080 {
			return Problem("请检查章节、用时、知识点和原文范围")
		}
		used := map[string]bool{}
		for _, k := range ch.Concepts {
			if k.ID == "" || k.Name == "" || k.Source < ch.Start || k.Source > ch.End || used[k.ID] {
				return Problem("请检查知识点标识、名称和原文段落")
			}
			if existing, ok := nodes[k.ID]; ok && (existing.Name != k.Name || !slices.Equal(existing.Requires, k.Requires)) {
				return Problem("同一知识点的名称和前置项须一致")
			}
			used[k.ID] = true
			nodes[k.ID] = k
		}
	}
	visiting, done := map[string]bool{}, map[string]bool{}
	var visit func(string, []string) error
	visit = func(id string, path []string) error {
		if done[id] {
			return nil
		}
		if visiting[id] {
			return Problem("循环依赖 " + strings.Join(append(path, id), " > "))
		}
		node, ok := nodes[id]
		if !ok {
			return Problem("前置知识点不存在 " + id)
		}
		visiting[id] = true
		for _, req := range node.Requires {
			if e := visit(req, append(path, id)); e != nil {
				return e
			}
		}
		visiting[id] = false
		done[id] = true
		return nil
	}
	for id := range nodes {
		if err := visit(id, nil); err != nil {
			return err
		}
	}
	return nil
}
func evidence(parts []Passage) string {
	var b strings.Builder
	for _, p := range parts {
		fmt.Fprintf(&b, "[%d] %s\n", p.Number, p.Text)
	}
	return b.String()
}

type Range struct {
	DocumentID string
	Start, End int
}

func (s Session) Draft(r Range) (Course, error) {
	defer s.Lock()()
	return s.draft(r, nil)
}
func (s Session) draft(r Range, job *Generation) (Course, error) {
	var c Course
	parts, e := s.Passages(r.DocumentID, r.Start, r.End)
	if e != nil {
		return c, e
	}
	if len(parts) == 0 {
		return c, Problem("选区没有可用段落")
	}
	// Preserve paragraph numbers even for long books. Drop prose before dropping headings.
	material := evidence(parts)
	if len(material) > 110000 {
		var sample []Passage
		step := (len(parts) + 299) / 300
		for i, p := range parts {
			if i%step == 0 || p.Text == "# "+p.Heading {
				r := []rune(p.Text)
				p.Text = string(r[:min(75, len(r))])
				sample = append(sample, p)
			}
		}
		material = evidence(sample)
	}
	e = s.generate("生成课程", `按引用的段落编号生成中文课程，章节按原文顺序覆盖选定范围，章下直接关联知识点。Start、End 为该章的首末段落编号。Source 必须是该章内真实段落编号。ID 为唯一短编号，Requires 为已存在的前置 ID 数组，无则 []。Minutes 包括阅读和测验，正整数。无法建课返回 {}。格式 {"Title":"课程","Goal":"学习目标","Chapters":[{"Title":"章名","Summary":"摘要","Difficulty":"基础","Minutes":30,"Start":1,"End":2,"Concepts":[{"ID":"k1","Name":"名称","Explanation":"简述","Source":1,"Requires":[]}]}]}`, map[string]any{"First": parts[0].Number, "Last": parts[len(parts)-1].Number, "Material": material}, &c)
	if e != nil {
		return c, e
	}
	c.Record = s.NewRecord()
	c.DocumentID = r.DocumentID
	c.Published = false
	c.Start = parts[0].Number
	c.End = parts[len(parts)-1].Number
	c.Revision = 1
	if e = checkCourse(c); e != nil {
		return c, e
	}
	return c, s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&c).Error; err != nil {
			return err
		}
		return finishGenerated(tx, job, c.ID)
	})
}
func (s Session) SaveCourse(input Course) (Course, error) {
	defer s.Lock()()
	var c Course
	if e := s.Load(input.ID, &c); e != nil {
		return c, e
	}
	if e := s.Load(c.DocumentID, &Document{}); e != nil {
		return c, e
	}
	if input.Revision != c.Revision {
		return c, Problem("课程已更新，请刷新后重新确认")
	}
	if c.Published {
		c.Record = s.NewRecord()
	}
	c.Title = input.Title
	c.Goal = input.Goal
	c.Chapters = input.Chapters
	c.Published = input.Published
	c.Revision++
	if e := checkCourse(c); e != nil {
		return c, e
	}
	return c, s.DB.Save(&c).Error
}

type Schedule struct {
	Plan  Plan
	Tasks []Task
}
type ScheduleInput struct {
	CourseID string
	Minutes  int
	ID       string
	Stamp    string
	Date     string
}

func (s Session) PreviewPlan(in ScheduleInput) (Schedule, error) {
	var out Schedule
	var c Course
	var p Profile
	if e := s.Load(in.CourseID, &c); e != nil {
		return out, e
	}
	if !c.Published {
		return out, Problem("请先确认课程")
	}
	if e := s.Load(c.DocumentID, &Document{}); e != nil {
		return out, e
	}
	if e := s.Scope().First(&p).Error; e != nil {
		return out, e
	}
	if in.Minutes < 1 || in.Minutes > 1440 {
		return out, Problem("每日学习时间应为 1～1440 分钟")
	}
	loc, e := time.LoadLocation(p.Timezone)
	if e != nil {
		return out, e
	}
	out.Plan = Plan{Record: s.NewRecord(), CourseID: c.ID, Title: c.Title, Minutes: in.Minutes, Timezone: p.Timezone, Threshold: 80}
	now := time.Now().In(loc)
	learned := map[string]bool{}
	day, used := 0, 0
	type work struct {
		chapter, minutes int
		concept          Concept
	}
	var pending []work
	for i, ch := range c.Chapters {
		for j, k := range ch.Concepts {
			n := ch.Minutes / len(ch.Concepts)
			if j < ch.Minutes%len(ch.Concepts) {
				n++
			}
			pending = append(pending, work{i, max(1, n), k})
		}
	}
	for len(pending) > 0 {
		idx := slices.IndexFunc(pending, func(w work) bool {
			for _, req := range w.concept.Requires {
				if !learned[req] {
					return false
				}
			}
			return true
		})
		if idx < 0 {
			return out, Problem("知识点依赖无法排期")
		}
		w := pending[idx]
		pending = slices.Delete(pending, idx, idx+1)
		if used > 0 && (used+w.minutes > in.Minutes || len(out.Tasks[len(out.Tasks)-1].Concepts) >= 20) {
			day++
			used = 0
		}
		if used == 0 || out.Tasks[len(out.Tasks)-1].Chapter != w.chapter {
			out.Tasks = append(out.Tasks, Task{Record: s.NewRecord(), CourseID: c.ID, PlanID: out.Plan.ID, Chapter: w.chapter, Date: now.AddDate(0, 0, day).Format(time.DateOnly), Status: "new", Position: c.Chapters[w.chapter].Start})
		}
		t := &out.Tasks[len(out.Tasks)-1]
		t.Concepts = append(t.Concepts, w.concept.ID)
		t.Minutes += w.minutes
		used += w.minutes
		learned[w.concept.ID] = true
	}
	out.Plan.Stamp = s.planStamp(out.Plan, out.Tasks[0].Date)
	return out, nil
}

// Bind confirmation to the exact account, immutable course, time zone and workload.
func (s Session) planStamp(p Plan, date string) string {
	mac := hmac.New(sha256.New, s.key)
	fmt.Fprintf(mac, "plan/%s/%s/%s/%d/%s/%s", s.User, p.ID, p.CourseID, p.Minutes, p.Timezone, date)
	return hex.EncodeToString(mac.Sum(nil))
}
func (s Session) ConfirmPlan(in ScheduleInput) (Plan, error) {
	defer s.Lock()()
	if len(in.ID) != 36 {
		return Plan{}, Problem("请重新预览")
	}
	var existing Plan
	if s.Load(in.ID, &existing) == nil {
		return existing, nil
	}
	preview, e := s.PreviewPlan(in)
	if e != nil {
		return Plan{}, e
	}
	if preview.Tasks[0].Date != in.Date {
		return Plan{}, Problem("日期已变更，请重新预览")
	}
	p := preview.Plan
	p.ID = in.ID
	if !hmac.Equal([]byte(in.Stamp), []byte(s.planStamp(p, in.Date))) {
		return Plan{}, Problem("计划已变更，请重新预览")
	}
	p.Stamp = ""
	p.Confirmed = true
	for i := range preview.Tasks {
		preview.Tasks[i].PlanID = p.ID
	}
	e = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(preview.Tasks, 100).Error
	})
	return p, e
}

type Reading struct {
	ID                string
	Position, Seconds int
	Review            bool
}

func (s Session) Read(in Reading) error {
	lock := &s.userLocks().reading
	lock.Lock()
	defer lock.Unlock()
	// Do not write back a task snapshot taken before a concurrent submission.
	return s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		var t Task
		var c Course
		if e := s.loadFrom(tx, in.ID, &t); e != nil {
			return e
		}
		if e := s.loadFrom(tx, t.CourseID, &c); e != nil {
			return e
		}
		if e := s.loadFrom(tx, c.DocumentID, &Document{}); e != nil {
			return e
		}
		ch := c.Chapters[t.Chapter]
		if in.Position < ch.Start || in.Position > ch.End {
			return Problem("阅读位置超出本章")
		}
		t.Position = in.Position
		t.Seconds += min(max(in.Seconds, 0), 120)
		if t.Status == "new" {
			t.Status = "learning"
		}
		if t.Status == "remedial" && in.Review {
			t.Reviewed = true
		}
		return tx.Save(&t).Error
	})
}
func (s Session) Mark(a Annotation) error {
	lock := &s.userLocks().reading
	lock.Lock()
	defer lock.Unlock()
	var task Task
	if e := s.Load(a.TaskID, &task); e != nil {
		return e
	}
	var c Course
	if e := s.Load(task.CourseID, &c); e != nil {
		return e
	}
	if e := s.Load(c.DocumentID, &Document{}); e != nil {
		return e
	}
	ch := c.Chapters[task.Chapter]
	if a.Position < ch.Start || a.Position > ch.End || len(a.Note) > 5000 || len(a.Quote) > 10000 {
		return Problem("请检查标注内容")
	}
	a.Record = s.NewRecord()
	return s.DB.Create(&a).Error
}
