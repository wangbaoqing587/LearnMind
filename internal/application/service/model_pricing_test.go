package service

import (
	"math"
	"testing"
	"time"

	"learnmind/internal/models/api"
	"learnmind/internal/types"
)

func TestSplitModelPrices(t *testing.T) {
	m := Model{Kind: "chat", InputPrice: api.Ptr(4.0), CachedInputPrice: api.Ptr(0.5), OutputPrice: api.Ptr(8.0)}
	data := types.TokenUsage{PromptTokens: 1000, CompletionTokens: 500, TotalTokens: 1500}
	data.SetPromptCacheUsage(800, 100, 100, true)
	u := usageCounts(data, "", "")
	check := func(m Model, row Usage, expected float64, unpriced int64) {
		t.Helper()
		row.applyPrices(m)
		if math.Abs(row.Cost-expected) > 1e-12 || row.UnpricedTokens != unpriced {
			t.Fatalf("cost=%v unpriced=%v, want %v / %v", row.Cost, row.UnpricedTokens, expected, unpriced)
		}
	}
	check(m, u, .0052, 0)
	check(m, usageCounts(types.TokenUsage{PromptTokens: 1000, CompletionTokens: 500}, "", ""), .008, 0)
	check(m, usageCounts(types.TokenUsage{TotalTokens: 1500}, "", ""), .012, 0)
	check(m, usageCounts(types.TokenUsage{PromptTokens: 1000, CompletionTokens: 200, TotalTokens: 1500}, "", ""), .008, 0)
	check(m, usageCounts(types.TokenUsage{}, "中文", "生成内容"), .000024, 0)
	check(m, usageCounts(types.TokenUsage{}, "测试", "好"), .000012, 0)
	check(Model{Price: 6}, u, .009, 0)
	check(Model{Kind: "embedding", InputPrice: api.Ptr(4.0)}, usageCounts(types.TokenUsage{TotalTokens: 1500}, "", ""), .006, 0)
	check(Model{Kind: "rerank", InputPrice: api.Ptr(4.0)}, usageCounts(types.TokenUsage{}, "1234", ""), .000012, 0)
	m.CachedInputPrice = nil
	check(m, u, .008, 0)
	m.CachedInputPrice = api.Ptr(0.0)
	check(m, u, .0048, 0)
	m.OutputPrice = nil
	check(m, u, .0008, 500)
	check(Model{}, u, 0, 1500)
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1), 100001} {
		for _, model := range []Model{{Price: bad}, {InputPrice: &bad}, {CachedInputPrice: &bad}, {OutputPrice: &bad}} {
			expect(t, !model.validPrices(), "invalid rate accepted")
		}
	}
}

func TestSplitPriceHistory(t *testing.T) {
	t.Setenv("SYSTEM_AES_KEY", "")
	dir := t.TempDir()
	store, err := Open(dir)
	success(t, err)
	store.LocalMail = true
	a, _ := register(t, store, "legacy-prices@example.invalid")
	m := Model{Record: a.NewRecord(), Name: "test-chat", Kind: "chat", Enabled: true, Price: 6}
	success(t, store.DB.Create(&m).Error)
	legacy := Usage{Record: a.NewRecord(), Model: m.Name, Status: "ok", Tokens: 1500, Cost: .009}
	success(t, store.DB.Create(&legacy).Error)
	for _, col := range []string{"input_price", "cached_input_price", "output_price"} {
		success(t, store.DB.Exec("ALTER TABLE models DROP COLUMN "+col).Error)
	}
	for _, col := range []string{"input_cost", "cached_input_cost", "output_cost", "other_cost", "unpriced_tokens"} {
		success(t, store.DB.Exec("ALTER TABLE usages DROP COLUMN "+col).Error)
	}
	store.Close()
	next, err := Open(dir)
	success(t, err)
	defer next.Close()
	a.Store = next
	m, err = a.model("chat")
	success(t, err)
	input, hit, output := m.prices()
	expect(t, *input == 6 && *hit == 6 && *output == 6, "legacy model rates")
	m.InputPrice, m.CachedInputPrice, m.OutputPrice = api.Ptr(4.0), api.Ptr(0.5), api.Ptr(8.0)
	m.Price = 0
	counts := types.TokenUsage{PromptTokens: 1000, CompletionTokens: 500}
	counts.SetPromptCacheUsage(800, 0, 200, true)
	success(t, a.measure(m, "答疑", time.Now(), usageCounts(counts, "", ""), nil))
	m.OutputPrice = api.Ptr(99.0)
	success(t, next.DB.Save(&m).Error)
	report, err := a.ModelUsage(UsageFilter{})
	success(t, err)
	g := report.Groups[0]
	expect(t, g.Calls == 2 && g.Unpriced == 0 && math.Abs(g.Cost-.0142) < 1e-12, "history repriced")
	expect(t, *g.InputCost == .0008 && *g.CachedInputCost == .0004 && *g.OutputCost == .004 && *g.OtherCost == .009, "incorrect group components")
	expect(t, report.Recent[1].InputCost == nil && report.Recent[1].Cost == legacy.Cost, "legacy charge changed")
	m.InputPrice, m.CachedInputPrice, m.OutputPrice = api.Ptr(0.0), nil, api.Ptr(0.0)
	success(t, a.measure(m, "免费", time.Now(), usageCounts(counts, "", ""), nil))
	m.OutputPrice = nil
	success(t, a.measure(m, "部分计价", time.Now(), usageCounts(counts, "", ""), nil))
	report, err = a.ModelUsage(UsageFilter{})
	success(t, err)
	expect(t, report.Groups[0].Unpriced == 1 && report.Groups[0].UnpricedTokens == 500, "free and unpriced mixed")
}
