package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// runGeneration holds the session lock across calls to the model. Answers to
// an existing paper must remain usable for the entire duration of those calls.
func TestAnswerWhileGenerationOwnsSessionLock(t *testing.T) {
	s, _ := register(t, newTestStore(t), "answers@example.invalid")
	p := testPaper(5, 0, 80)
	p.Record, p.Practice = s.NewRecord(), true
	success(t, s.DB.Create(&p).Error)
	unlock := s.Lock()
	defer unlock()
	ctx, cancel := context.WithTimeout(s.Context, 2*time.Second)
	defer cancel()
	s.Context = ctx
	type result struct {
		paper Paper
		err   error
	}
	save := func(in Submission) Paper {
		t.Helper()
		ch := make(chan result, 1)
		go func() {
			value, err := s.Answer(in)
			ch <- result{value, err}
		}()
		select {
		case r := <-ch:
			success(t, r.err)
			return r.paper
		case <-ctx.Done():
			t.Fatal("answer blocked by model generation")
			return Paper{}
		}
	}
	in := Submission{ID: p.ID, Version: 1, Answers: map[string][]int{}}
	for _, q := range p.Questions {
		in.Answers[q.ID] = []int{0}
		saved := save(in)
		expect(t, saved.Status == "open" && saved.Version == in.Version+1 && len(saved.Answers) == len(in.Answers), "missing progress")
		expect(t, saved.Questions[0].Correct == nil && saved.Questions[0].Quote == "", "leaked correct answers")
		in.Version = saved.Version
	}
	in.Submit = true
	graded := save(in)
	expect(t, graded.Status == "graded" && graded.Right == 5, "failed to submit during generation")
}

func TestConcurrentAnswerVersion(t *testing.T) {
	s, _ := register(t, newTestStore(t), "answer-version@example.invalid")
	p := testPaper(5, 0, 80)
	p.Record, p.Practice = s.NewRecord(), true
	success(t, s.DB.Create(&p).Error)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Answer(Submission{ID: p.ID, Version: 1, Answers: map[string][]int{"0": {i}}})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	var ok, conflict int
	for err := range results {
		if err == nil {
			ok++
		} else if errors.Is(err, Problem("作答已在其他窗口更新，请刷新后继续")) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	expect(t, ok == 1 && conflict == 1, "two windows must not both save the same version")
	var saved Paper
	success(t, s.Load(p.ID, &saved))
	expect(t, saved.Version == 2 && len(saved.Answers["0"]) == 1, "unexpected stored version")
}
