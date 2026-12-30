package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Deterministic protocol tests exercise source positions and option shuffling.
// They deliberately make no claim about any external model's correctness.
func TestEvidenceAndAnswerFixtures(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires local protocol fixture")
	}
	s := newTestStore(t)
	a, _ := register(t, s, "calibration@example.invalid")
	success(t, a.Configure(ModelRequest{Model: Model{Kind: "chat", Name: "arithmetic", URL: url}, Action: "enable", Key: "sample-key"}))
	l, e := a.SaveLibrary(Library{Name: "算术"})
	success(t, e)
	var facts []string
	for i := 0; i < 50; i++ {
		facts = append(facts, fmt.Sprintf("%d 加 1 得 %d。", i+1, i+2))
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, e := z.Create("word/document.xml")
	success(t, e)
	fmt.Fprint(f, "<document><p><t>"+strings.Join(facts, "</t></p><p><t>")+"</t></p></document>")
	success(t, z.Close())
	pages, _ := json.Marshal(facts)
	var docs []Document
	for _, file := range []struct {
		name  string
		data  []byte
		pages string
	}{
		{"基础.md", []byte(strings.Join(facts, "\n")), ""},
		{"基础.docx", buf.Bytes(), ""},
		{"基础.pdf", []byte("%PDF-1.7"), string(pages)},
	} {
		d, e := a.Import(l.ID, file.name, "", file.data, file.pages)
		success(t, e)
		docs = append(docs, ready(t, a, d))
	}
	for i, fact := range facts {
		d := docs[i%len(docs)]
		msg, e := a.Ask(Inquiry{DocumentID: d.ID, Position: i + 1, Selection: fact, Text: "请解释选区"}, func(string) {})
		success(t, e)
		expect(t, len(msg.Sources) == 1 && msg.Answer == fact+"[1]", "unsupported claim", i)
		ref := msg.Sources[0]
		expect(t, ref.Number == i+1 && ref.DocumentID == d.ID && ref.Excerpt == fact && (d.Format != "pdf" || ref.Page == i+1), "wrong citation", i)
	}
	for _, text := range []string{"银河系", "沙漠", "通货膨胀", "光合作用", "粤剧", "月球", "民法", "雪豹", "气象", "诗歌"} {
		msg, e := a.Ask(Inquiry{DocumentID: docs[0].ID, Text: text}, func(string) {})
		success(t, e)
		expect(t, len(msg.Sources) == 0 && strings.Contains(msg.Answer, "依据不足"), "did not abstain")
	}
	c := Course{Record: a.NewRecord(), Published: true, DocumentID: docs[0].ID, Title: "口算", Start: 1, End: 50, Goal: "加法"}
	for i := 0; i < 10; i++ {
		c.Chapters = append(c.Chapters, Chapter{Title: "加法", Start: 5*i + 1, End: 5*i + 5, Minutes: 30, Concepts: []Concept{{ID: fmt.Sprint(i), Name: "加一", Source: 5*i + 1}}})
	}
	success(t, s.DB.Create(&c).Error)
	p, e := a.PreviewPlan(ScheduleInput{CourseID: c.ID, Minutes: 30})
	success(t, e)
	_, e = a.ConfirmPlan(ScheduleInput{CourseID: c.ID, Minutes: 30, ID: p.Plan.ID, Date: p.Tasks[0].Date, Stamp: p.Plan.Stamp})
	success(t, e)
	snapshot, e := a.Snapshot()
	success(t, e)
	seen := map[int]bool{}
	for _, task := range snapshot.Tasks {
		paper, e := a.NewPaper(ExamRequest{TaskID: task.ID})
		success(t, e)
		var internal Paper
		success(t, a.Load(paper.ID, &internal))
		for _, q := range internal.Questions {
			expect(t, q.Source > 0 && q.Source <= 50 && !seen[q.Source] && q.Quote == facts[q.Source-1], "wrong item evidence", q.Source)
			seen[q.Source] = true
			for j, opt := range q.Options {
				expected := opt == "正确" || opt == fmt.Sprint(q.Source+1) || opt == fmt.Sprintf("1 + %d", q.Source)
				actual := false
				for _, idx := range q.Correct {
					if idx == j {
						actual = true
					}
				}
				expect(t, expected == actual, "incorrect answer", q.Source, opt)
			}
		}
	}
	expect(t, len(seen) == 50, "wrong sample count")
	t.Log("50 exact citations, 10 abstentions and 50 graded-item keys verified against synthetic source data")
}
