package service

import (
	"learnmind/internal/models/api"
	"learnmind/internal/types"
	"testing"
	"time"
)

func TestModelUsageReport(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "usage1@example.invalid")
	b, _ := register(t, store, "usage2@example.invalid")
	now := time.Date(2026, 12, 30, 1, 0, 0, 0, time.FixedZone("CST", 8*3600))
	start := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	add := func(s Session, at time.Time, name, purpose string, n int) Usage {
		u := Usage{Record: s.NewRecord(), Model: name, Purpose: purpose, Status: "ok", Tokens: n, Cost: float64(n) / 1000}
		u.CreatedAt = at
		return u
	}
	var events []Usage
	for i := 0; i < 105; i++ {
		events = append(events, add(a, now.Add(time.Duration(i)*time.Second), "chat", "答疑", 10))
	}
	events = append(events, add(a, start, "chat", "出题", 7), add(a, start.Add(-time.Second), "chat", "出题", 888),
		add(a, start.AddDate(0, 0, -8), "chat", "答疑", 444), add(a, now, "embedding", "向量化", 21),
		add(b, now, "chat", "答疑", 1000), add(b, now, "secret", "向量化", 2000))
	events[1].Cost = 0
	events[2].Quality = "estimated"
	events[3].Status = "failed"
	success(t, store.DB.Create(&events).Error)
	r, e := a.usageAt(UsageFilter{Days: 7}, now)
	success(t, e)
	expect(t, r.From == "2026-12-23" && r.Through == "2026-12-29", "UTC dates")
	expect(t, len(r.Models) == 2 && len(r.Groups) == 2 && len(r.Daily) == 3 && len(r.Recent) == 100, "scope or 100-row limit")
	g := r.Groups[0]
	expect(t, g.Calls == 106 && g.Failed == 1 && g.Key == "chat" && g.Tokens == 1057 && g.Cost > 1.04699 && g.Cost < 1.04701 && g.Unpriced == 1 && g.Estimated == 1 && g.Unknown == 105 && g.InputTokens == nil, "summary mismatch")
	expect(t, r.Recent[0].ID == events[104].ID && r.Recent[99].ID == events[5].ID, "sort order")
	r, e = a.usageAt(UsageFilter{Days: 7, Model: "chat", Group: "purpose"}, now)
	success(t, e)
	expect(t, len(r.Models) == 2 && len(r.Groups) == 2 && r.Groups[1].Key == "出题" && r.Groups[1].Tokens == 7 && len(r.Daily) == 3, "filter mismatch")
	r, e = a.usageAt(UsageFilter{Days: 7, Model: "secret"}, now)
	success(t, e)
	expect(t, len(r.Recent)+len(r.Daily)+len(r.Groups) == 0, "foreign account data")
	for _, f := range []UsageFilter{{Group: "owner"}, {Days: -1}, {Days: 91}, {Group: "COUNT(*)"}} {
		_, err := a.ModelUsage(f)
		expect(t, err != nil, "invalid filter")
	}
}
func TestModelUsageMeter(t *testing.T) {
	a, _ := register(t, newTestStore(t), "counts@example.invalid")
	m := Model{Name: "fixture", Price: 10}
	u := types.TokenUsage{PromptTokens: 30, CompletionTokens: 9, TotalTokens: 39}
	u.SetPromptCacheUsage(25, 3, 2, true)
	success(t, a.measure(m, "测试", time.Now(), usageCounts(u, "ignore", ""), nil))
	success(t, a.measure(m, "测试", time.Now(), usageCounts(types.TokenUsage{}, "中文", "生成内容"), nil))
	r, err := a.ModelUsage(UsageFilter{})
	success(t, err)
	g := r.Groups[0]
	expect(t, g.Tokens == 43 && *g.CacheRead == 25 && *g.CacheWrite == 3 && *g.InputTokens == 32 && *g.OutputTokens == 11 && g.Estimated == 1 && g.Unknown == 0, "cache double count or split mismatch")
	expect(t, r.Recent[0].Quality == "estimated" && r.Recent[1].Quality == "reported", "quality mismatch")
	expect(t, usageCounts(types.TokenUsage{TotalTokens: 100}, "", "").InputTokens == nil, "total only")
	o := &usageObservation{}
	ctx := api.WithUsageObserver(a.Context, o)
	api.EmbeddingUsage{Total: 50}.Record(ctx)
	expect(t, o.measured.PromptTokens == 50, "embedding usage")
}

func TestLegacyModelUsageUpgrade(t *testing.T) {
	t.Setenv("SYSTEM_AES_KEY", "")
	dir := t.TempDir()
	store, err := Open(dir)
	success(t, err)
	store.LocalMail = true
	account, _ := register(t, store, "legacy-usage@example.invalid")
	old := Usage{Record: account.NewRecord(), Model: "legacy", Purpose: "答疑", Tokens: 150, Cost: 0.0123, Status: "ok"}
	success(t, store.DB.Create(&old).Error)
	for _, name := range []string{"input_tokens", "output_tokens", "cache_read", "cache_write", "quality"} {
		success(t, store.DB.Exec("ALTER TABLE usages DROP COLUMN "+name).Error)
	}
	store.Close()
	next, err := Open(dir)
	success(t, err)
	defer next.Close()
	account.Store = next
	report, err := account.ModelUsage(UsageFilter{})
	success(t, err)
	expect(t, len(report.Recent) == 1 && report.Recent[0].ID == old.ID, "missing original usage")
	g := report.Groups[0]
	expect(t, g.InputTokens == nil && g.OutputTokens == nil && g.CacheRead == nil && g.CacheWrite == nil && g.Unknown == 1 && g.Tokens == 150 && g.Cost == old.Cost, "legacy usage altered")
	success(t, account.measure(Model{Name: "legacy", Price: 10}, "答疑", time.Now(), usageCounts(types.TokenUsage{PromptTokens: 4, CompletionTokens: 6}, "", ""), nil))
	report, err = account.ModelUsage(UsageFilter{})
	success(t, err)
	g = report.Groups[0]
	expect(t, g.Calls == 2 && g.Tokens == 160 && g.Unknown == 1 && *g.InputTokens == 4 && *g.OutputTokens == 6, "mixed usage history")
}
