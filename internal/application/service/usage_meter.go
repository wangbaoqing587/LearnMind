// Adapted from the upstream project internal/modelgov/{event,media}.go (MIT).
// See licenses/ThirdPartyNotices.txt.
package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"learnmind/internal/models/api"
	"learnmind/internal/types"
)

// Cache reads and writes are subsets of the prompt, never extra tokens.
// For old records and providers that return only a total, leave the split NULL.
func usageCounts(u types.TokenUsage, input, output string) Usage {
	const limit = 1<<31 - 1
	in, out := min(limit, max(0, u.PromptTokens)), min(limit, max(0, u.CompletionTokens))
	total := max(in+out, min(limit, u.TotalTokens))
	row := Usage{Tokens: total, Quality: "reported"}
	if total == 0 {
		if input == "" && output == "" {
			return Usage{Quality: "unknown"}
		}
		// Preserve the existing aggregate character estimate and its rounding.
		n := utf8.RuneCountInString(input)
		row.Tokens = (n+utf8.RuneCountInString(output))/2 + 1
		row.Quality = "estimated"
		if n > 0 {
			in = min(row.Tokens, n/2+1)
			if output != "" {
				in = min(in, row.Tokens-1)
			}
		}
		out = row.Tokens - in
	}
	if in+out > 0 {
		row.InputTokens, row.OutputTokens = &in, &out
	}
	if u.CacheReported && row.Quality == "reported" {
		read := min(in, max(0, u.CacheReadTokens, u.CachedTokens))
		write := min(in-read, max(0, u.CacheWriteTokens))
		row.CacheRead, row.CacheWrite = &read, &write
	}
	return row
}

func (s Session) measure(m Model, purpose string, start time.Time, u Usage, err error) error {
	// An HTTP rejection carries no billable usage. Do not count an estimate.
	var upstream *api.HTTPError
	if errors.As(err, &upstream) {
		u = Usage{Quality: "unknown"}
	}
	u.Record, u.Purpose, u.Model, u.Template = s.NewRecord(), purpose, m.Name, "v1"
	u.Millis, u.Status = time.Since(start).Milliseconds(), "ok"
	u.applyPricesAt(m, start)
	var hint string
	if err != nil {
		u.Status = "failed"
		u.ErrorKind, hint = classifyConnectionError(err)
	}
	if e := s.DB.Create(&u).Error; e != nil {
		return e
	}
	if err != nil {
		return Problem(u.ErrorKind + "。" + hint)
	}
	return nil
}

// A protocol may split an upload into several requests. Keep observations
// local to their batch so parallel reranks can't share counters.
type usageObservation struct {
	session  Session
	model    Model
	purpose  string
	start    time.Time
	measured types.TokenUsage
	stopped  bool
}

func (o *usageObservation) Observe(u types.TokenUsage) { o.measured = u }
func (o *usageObservation) Retry(previous error) error {
	_ = o.session.measure(o.model, o.purpose, o.start, usageCounts(o.measured, "", ""), previous)
	if err := o.session.allowed(); err != nil {
		o.stopped = true
		return err
	}
	o.start, o.measured = time.Now(), types.TokenUsage{}
	return nil
}
func (s Session) batchMeter(m Model, purpose string) api.BatchMeter {
	return func(ctx context.Context, query string, texts []string, _ int, send func(context.Context) error) error {
		if err := s.allowed(); err != nil {
			return err
		}
		o := &usageObservation{session: s, model: m, purpose: purpose, start: time.Now()}
		err := send(api.WithUsageObserver(ctx, o))
		if o.stopped {
			return err
		}
		input := ""
		if err == nil && o.measured.TotalTokens == 0 {
			input = query + strings.Join(texts, "")
		}
		return s.measure(m, purpose, o.start, usageCounts(o.measured, input, ""), err)
	}
}
