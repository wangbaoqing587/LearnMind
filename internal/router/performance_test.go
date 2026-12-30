package router

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	svc "learnmind/internal/application/service"
)

// Only the explicit loopback integration harness runs this test. Results
// include authentication, Gin routing, network transport and persistence.
func TestConcurrentWorkflows(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires local protocol fixture")
	}
	s, e := svc.Open(t.TempDir())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e)
	defer s.Close()
	s.LocalMail = true
	server := httptest.NewServer(New(s))
	defer server.Close()
	type student struct {
		a          svc.Session
		token, doc string
		tasks      []svc.Task
		exams      []svc.Submission
	}
	var users []student
	ctx := context.Background()
	const concurrency = 20
	const cycles = 5
	for i := 0; i < concurrency; i++ {
		req := svc.Credentials{Email: fmt.Sprintf("student%d@example.invalid", i), Action: "verify"}
		verify, e := s.Account(ctx, req, "loopback")
		must(e)
		req.Password = "temporary-learning"
		req.Code = verify["LocalCode"]
		req.Action = "register"
		registered, e := s.Account(ctx, req, "loopback")
		must(e)
		a, e := s.Authenticate(ctx, registered["Token"])
		must(e)
		must(a.Configure(svc.ModelRequest{Model: svc.Model{Kind: "chat", URL: url, Name: "fixture"}, Action: "enable", Key: "sample-key"}))
		lib, e := a.SaveLibrary(svc.Library{Name: "统计"})
		must(e)
		doc, e := a.Import(lib.ID, "教材.md", "", []byte("# 条件概率\n条件概率是已知某个条件成立时事件发生的概率。"), "")
		must(e)
		for start := time.Now(); doc.Status != "ready"; {
			if time.Since(start) > 5*time.Second {
				t.Fatal("parse timeout")
			}
			time.Sleep(10 * time.Millisecond)
			must(a.Load(doc.ID, &doc))
		}
		course := svc.Course{Record: a.NewRecord(), Published: true, DocumentID: doc.ID, Title: "概率入门", Start: 1, End: 2, Goal: "概率"}
		for k := 0; k < cycles; k++ {
			course.Chapters = append(course.Chapters, svc.Chapter{Title: "条件概率", Start: 1, End: 2, Minutes: 30, Concepts: []svc.Concept{{ID: fmt.Sprint(k), Name: "条件概率", Source: 2}}})
		}
		must(s.DB.Create(&course).Error)
		preview, e := a.PreviewPlan(svc.ScheduleInput{CourseID: course.ID, Minutes: 30})
		must(e)
		_, e = a.ConfirmPlan(svc.ScheduleInput{CourseID: course.ID, Minutes: 30, ID: preview.Plan.ID, Date: preview.Tasks[0].Date, Stamp: preview.Plan.Stamp})
		must(e)
		snapshot, e := a.Snapshot()
		must(e)
		users = append(users, student{a, registered["Token"], doc.ID, snapshot.Tasks, nil})
	}
	client := &http.Client{Timeout: 15 * time.Second}
	measure := func(name, path string, limit time.Duration, body func(student, int) any) {
		times := make([]time.Duration, cycles*concurrency)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for u, who := range users {
			wg.Go(func() {
				<-start
				for k := 0; k < cycles; k++ {
					payload, _ := json.Marshal(body(who, k))
					req, err := http.NewRequest("POST", server.URL+"/api/v1/"+path, bytes.NewReader(payload))
					if err != nil {
						t.Error(err)
						return
					}
					req.Header.Set("Authorization", "Bearer "+who.token)
					req.Header.Set("Content-Type", "application/json")
					before := time.Now()
					res, err := client.Do(req)
					if err != nil {
						t.Error(err)
						return
					}
					if res.StatusCode != 200 {
						res.Body.Close()
						t.Errorf("unexpected %d", res.StatusCode)
						return
					}
					var elapsed time.Duration
					if path == "assistant" {
						stream := bufio.NewReader(res.Body)
						line, err := stream.ReadString('\n')
						elapsed = time.Since(before)
						if err != nil || !strings.Contains(line, "delta") {
							t.Errorf("missing first delta")
						}
						var answer string
						for {
							line, e := stream.ReadString('\n')
							if e != nil {
								break
							}
							answer = line
						}
						if !strings.Contains(answer, "[1]") || !strings.Contains(answer, who.doc) {
							t.Error("missing citation")
						}
					} else if path == "workspace" {
						var w svc.Workspace
						if json.NewDecoder(res.Body).Decode(&w) != nil || w.Email != who.a.Email || len(w.Tasks) != cycles {
							t.Error("wrong dashboard")
						}
						elapsed = time.Since(before)
					} else {
						var p svc.Paper
						if json.NewDecoder(res.Body).Decode(&p) != nil || p.Score != 100 || p.Total != 10 || !p.Passed {
							t.Error("wrong score")
						}
						elapsed = time.Since(before)
					}
					res.Body.Close()
					times[u*cycles+k] = elapsed
				}
			})
		}
		close(start)
		wg.Wait()
		slices.Sort(times)
		p95 := times[len(times)*95/100-1]
		t.Logf("%s  n=%d  concurrency=%d  p95=%v  max=%v", name, len(times), concurrency, p95, times[len(times)-1])
		if p95 > limit || times[0] <= 0 {
			t.Errorf("%s target not met", name)
		}
	}
	for _, name := range []string{"home", "task list"} {
		measure(name, "workspace", 2*time.Second, func(student, int) any { return struct{}{} })
	}
	measure("first answer", "assistant", 5*time.Second, func(w student, k int) any {
		return svc.Inquiry{DocumentID: w.doc, Text: "条件概率", Selection: "条件概率是已知某个条件成立时事件发生的概率。", Position: 2}
	})
	var elapsed []int64
	for u, who := range users {
		snapshot, e := who.a.Snapshot()
		must(e)
		for _, v := range snapshot.Usage {
			if v.Purpose == "引用答疑" {
				elapsed = append(elapsed, v.Millis)
			}
		}
		for _, task := range who.tasks {
			paper := svc.Paper{Record: who.a.NewRecord(), DocumentID: who.doc, TaskID: task.ID, CourseID: task.CourseID, Threshold: 80, Concepts: task.Concepts, Version: 1, Status: "open", Attempt: 1}
			answers := map[string][]int{}
			for i := 0; i < 10; i++ {
				id := fmt.Sprint(i)
				paper.Questions = append(paper.Questions, svc.Question{ID: id, Kind: "单选", Concept: task.Concepts[0], Correct: []int{0}, Options: []string{"正确", "错误"}, Source: 2, Quote: "条件概率"})
				answers[id] = []int{0}
			}
			must(s.DB.Create(&paper).Error)
			must(s.DB.Model(&task).Update("status", "open").Error)
			users[u].exams = append(users[u].exams, svc.Submission{ID: paper.ID, Version: 1, Answers: answers, Submit: true})
		}
	}
	if len(elapsed) != cycles*concurrency {
		t.Fatal("model usage count")
	}
	slices.Sort(elapsed)
	t.Logf("model fixture n=%d p95=%dms", len(elapsed), elapsed[94])
	measure("10-item grade", "papers/answer", 2*time.Second, func(w student, k int) any { return w.exams[k] })
	for _, who := range users {
		snapshot, e := who.a.Snapshot()
		must(e)
		for _, task := range snapshot.Tasks {
			if task.Status != "completed" {
				t.Fatal("lost progress")
			}
		}
	}
}
