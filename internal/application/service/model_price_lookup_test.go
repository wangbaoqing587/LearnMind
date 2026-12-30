package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"learnmind/internal/models/api"
	"learnmind/internal/models/pricing"
	"learnmind/internal/types"
)

func TestModelPriceIsolationAndActivation(t *testing.T) {
	store := newTestStore(t)
	a, _ := register(t, store, "quote-a@example.invalid")
	b, _ := register(t, store, "quote-b@example.invalid")
	config := Model{Kind: "chat", Provider: "openai", Catalog: true, URL: "https://api.openai.com/v1", Name: "test-chat", Enabled: true, InputPrice: api.Ptr(88.0)}
	cfg := config
	cfg.Record = a.NewRecord()
	success(t, store.DB.Create(&cfg).Error)
	other := config
	other.Record = b.NewRecord()
	success(t, store.DB.Create(&other).Error)
	lookup := PriceLookup{Target: cfg.priceTarget()}
	count := 0
	read := func(_ context.Context, url string) ([]byte, error) {
		count++
		switch url {
		case "https://models.dev/api.json":
			return []byte(`{"openai":{"models":{"test-chat":{"id":"test-chat","cost":{"input":1,"cache_read":0.1,"output":2,"tiers":[{"tier":{"type":"context","size":999},"input":2,"cache_read":0.2,"output":4}]}}}}}`), nil
		case "https://api.frankfurter.dev/v1/latest?from=USD&to=CNY":
			return []byte(fmt.Sprintf(`{"amount":1,"base":"USD","date":%q,"rates":{"CNY":7}}`, time.Now().UTC().Format(time.DateOnly))), nil
		}
		t.Fatalf("unexpected URL %q", url)
		return nil, nil
	}
	invalid := lookup
	invalid.URL = "https://example.invalid/v1"
	_, err := a.lookupPrice(invalid, read)
	expect(t, err != nil && count == 0, "custom endpoint got official prices")
	quote, err := a.lookupPrice(lookup, read)
	success(t, err)
	workspace, err := a.Snapshot()
	success(t, err)
	expect(t, len(workspace.ModelPrices) == 0 && *workspace.Models[0].InputPrice == 88 && len(workspace.Usage) == 0, "preview changed state")
	other.PriceID = quote.ID
	expect(t, b.Configure(ModelRequest{Model: other, Action: "price"}) != nil, "quote crossed accounts")
	cfg.PriceID = quote.ID
	for _, field := range []string{"name", "kind", "provider", "url"} {
		bad := cfg
		switch field {
		case "name":
			bad.Name += "-other"
		case "kind":
			bad.Kind = "embedding"
		case "provider":
			bad.Provider = "openrouter"
		case "url":
			bad.URL += "/other"
		}
		expect(t, a.attachPrice(&bad, true) != nil, "quote crossed route", field)
	}
	success(t, a.Configure(ModelRequest{Model: cfg, Action: "price"}))
	expect(t, a.Configure(ModelRequest{Model: cfg, Action: "price"}) != nil, "old version accepted")
	workspace, err = a.Snapshot()
	success(t, err)
	expect(t, len(workspace.ModelPrices) == 1 && len(workspace.Usage) == 0 && workspace.ModelPrices[0].Saved && *workspace.Models[0].OutputPrice == 14, "price-only save sent a probe or lost price")
	cross, err := b.Snapshot()
	success(t, err)
	expect(t, len(cross.ModelPrices) == 0, "visible to other user")
	reloaded, err := a.model("chat")
	success(t, err)
	counts := types.TokenUsage{PromptTokens: 1000, CompletionTokens: 100}
	counts.SetPromptCacheUsage(400, 0, 600, true)
	success(t, a.measure(reloaded, "课程", time.Now(), usageCounts(counts, "", ""), nil))
	report, err := a.ModelUsage(UsageFilter{})
	success(t, err)
	expect(t, math.Abs(report.Recent[0].Cost-.01176) < 1e-10 && count == 2, "wrong tier total or extra network request", report.Recent[0].Cost)
	newer, err := a.lookupPrice(lookup, read)
	success(t, err)
	success(t, store.DB.Model(&newer).Update("created_at", time.Now().Add(-2*time.Hour)).Error)
	reloaded.PriceID = newer.ID
	expect(t, a.Configure(ModelRequest{Model: reloaded, Action: "price"}) != nil, "expired draft accepted")
	next, err := a.lookupPrice(lookup, read)
	success(t, err)
	reloaded.PriceID = next.ID
	success(t, a.Configure(ModelRequest{Model: reloaded, Action: "price"}))
	workspace, err = a.Snapshot()
	success(t, err)
	expect(t, len(workspace.ModelPrices) == 1 && workspace.ModelPrices[0].ID == next.ID, "superseded price retained")
	bad := PriceLookup{Target: pricing.Target{Provider: "zhipu", Kind: "chat", Name: "glm-5.3", URL: "https://open.bigmodel.cn/api/paas/v4"}, AI: true}
	_, err = b.lookupPrice(bad, func(_ context.Context, url string) ([]byte, error) { return nil, pricing.ErrNetwork })
	expect(t, err != nil && strings.Contains(err.Error(), "网络"), "network diagnostics", err)
}

func TestPriceQueryNeedsEnabledChatForAIOnly(t *testing.T) {
	s, _ := register(t, newTestStore(t), "quote-test@example.invalid")
	in := PriceLookup{Target: pricing.Target{Kind: "chat", Provider: "zhipu", Name: "glm-5.3", URL: "https://open.bigmodel.cn/api/paas/v4"}, AI: true}
	_, err := s.lookupPrice(in, func(context.Context, string) ([]byte, error) {
		t.Fatal("queried website without chat")
		return nil, nil
	})
	expect(t, err != nil && strings.Contains(err.Error(), "生成模型"), "missing AI configuration")
}
