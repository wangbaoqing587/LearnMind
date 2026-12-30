package pricing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"learnmind/internal/models"
)

func fixture(data string) Reader {
	return func(_ context.Context, url string) ([]byte, error) {
		if url == exchangeURL {
			return []byte(fmt.Sprintf(`{"amount":1,"base":"USD","date":%q,"rates":{"CNY":7.2}}`, time.Now().UTC().Format(time.DateOnly))), nil
		}
		return []byte(data), nil
	}
}

func TestDirectoryTierAndCurrency(t *testing.T) {
	raw := `{"openai":{"models":{"test":{"id":"test","cost":{"input":0.5,"output":2,"cache_read":0,"tiers":[{"tier":{"size":200,"type":"context"},"input":1.5,"output":3.5}]}}}}}`
	model := Target{Provider: "openai", Kind: "chat", Name: "test"}
	lookup := func(read Reader) (Quote, error) { return Lookup(t.Context(), model, models.ModelSpec{}, read, nil) }
	quote, err := lookup(fixture(raw))
	if err != nil {
		t.Fatal(err)
	}
	if *quote.Original.Input != .5 || *quote.CNY.Output != 14.4 || *quote.CNY.Cached != 0 || quote.ExchangeDate == "" {
		t.Fatal("incorrect exchange or free cache")
	}
	if *quote.At(time.Now(), 200).Input != 3.6 || *quote.At(time.Now(), 201).Input != 10.8 {
		t.Fatal("wrong tier")
	}
	for _, bad := range []string{strings.Replace(raw, "0.5", "-2", 1), strings.Replace(raw, "0.5", "null", 1), strings.Replace(raw, "context", "image", 1), strings.Replace(raw, "openai", "openrouter", 1)} {
		if _, err = lookup(fixture(bad)); err == nil {
			t.Fatal("accepted invalid source", bad)
		}
	}
	for _, fx := range []string{`{"amount":1,"base":"USD","date":"2001-01-01","rates":{"CNY":7}}`, `{}`, `{"amount":1,"base":"USD","date":"2999-12-31","rates":{"CNY":7}}`} {
		_, err = lookup(func(ctx context.Context, url string) ([]byte, error) {
			if url == exchangeURL {
				return []byte(fx), nil
			}
			return []byte(raw), nil
		})
		if !errors.Is(err, ErrExchange) {
			t.Fatal("invalid exchange accepted")
		}
	}
	model.Kind = "embedding"
	if _, err = lookup(fixture(raw)); err == nil {
		t.Fatal("matched wrong task")
	}
	model.Kind = "chat"
	spec := models.ModelSpec{ID: model.Name, Cost: &models.ModelCost{Input: 1, Output: 3}}
	quote, err = Lookup(t.Context(), model, spec, fixture("{}"), nil)
	if err != nil || quote.Source != "builtin" || *quote.CNY.Input != 7.2 {
		t.Fatal("unlabelled catalogue fallback", err)
	}
	model.Name = "test-2"
	if _, err = Lookup(t.Context(), model, spec, fixture("{}"), nil); err == nil {
		t.Fatal("family price was reused")
	}
}

func TestOpenRouterRates(t *testing.T) {
	model := Target{Kind: "chat", Provider: "openrouter", Name: "a/b"}
	raw := `{"data":[{"id":"a/b","pricing":{"prompt":"0.000001","completion":"0.000003","input_cache_read":"0.00000001"}}]}`
	q, err := Lookup(t.Context(), model, models.ModelSpec{}, fixture(raw), nil)
	if err != nil || *q.CNY.Input != 7.2 || *q.CNY.Output != 21.6 || *q.CNY.Cached != .072 || q.SourceURL != routerURL {
		t.Fatal(q, err)
	}
	for _, bad := range []string{strings.Replace(raw, "0.000001", "-1", 1), strings.Replace(raw, "completion", "other", 1), strings.Replace(raw, "prompt", "request", 1), strings.Replace(raw, "a/b", "a/b-pro", 1)} {
		if _, err := Lookup(t.Context(), model, models.ModelSpec{}, fixture(bad), nil); err == nil {
			t.Fatal("unsupported price", bad)
		}
	}
	model.Kind = "embedding"
	q, err = Lookup(t.Context(), model, models.ModelSpec{}, fixture(raw), nil)
	if err != nil || q.SourceURL != embeddingURL || q.CNY.Cached != nil || q.CNY.Output != nil {
		t.Fatal(q, err)
	}
}

func TestDeepSeekPriceColumnsAndSchedule(t *testing.T) {
	raw := `<table><tr><td>模型</td><td>flash<sup>(1)</sup></td><td>pro</td></tr>`
	for i, title := range []string{"百万tokens输入<br>（缓存命中）", "百万tokens输入（缓存未命中）", "百万tokens输出"} {
		raw += fmt.Sprintf(`<tr><td>%s</td><td>空闲时段</td><td>0.01元</td><td>%d元</td></tr><tr><td>高峰时段</td><td>0.02元</td><td>%d元</td></tr>`, title, i+1, 2*(i+1))
	}
	raw += "</table>北京时间周一至周五（不含中国法定节假日）9:00 - 12:00、14:00 - 18:00 为高峰时段"
	q, err := Lookup(t.Context(), Target{Provider: "deepseek", Kind: "chat", Name: "pro"}, models.ModelSpec{}, fixture(raw), nil)
	if err != nil || *q.Peak.Cached != 2 || *q.CNY.Output != 3 {
		t.Fatal(err)
	}
	for sample, peak := range map[string]bool{
		"2026-12-29 08:59": false, "2026-12-29 09:00": true, "2026-12-29 12:00": false, "2026-12-29 14:00": true,
		"2026-12-29 18:00": false, "2026-12-26 11:59": false, "2027-01-01 10:00": false, "2027-02-05 10:00": false,
	} {
		d, _ := time.ParseInLocation("2006-01-02 15:04", sample, beijing)
		if (*q.At(d.UTC(), 100).Input == 4) != peak {
			t.Error(sample)
		}
	}
	if _, err := deepSeek(t.Context(), "pro", fixture(strings.Replace(raw, "18:00", "20:00", 1))); !errors.Is(err, ErrEvidence) {
		t.Fatal("unknown schedule accepted")
	}
}

func TestAIOnlySelectsDocumentedCells(t *testing.T) {
	page := `<script>secret</script><table><tr><th>模型</th><th>输入（元/百万 Tokens）</th><th>输出（元/百万 Tokens）</th></tr>
 <tr><td>GLM-5.3-flash</td><td>1</td><td>2</td></tr><tr><td>GLM-5.3</td><td>3</td><td>6</td></tr></table>`
	target := Target{Provider: "zhipu", Kind: "chat", Name: "glm-5.3"}
	lookup := func(result string) (Quote, error) {
		return Lookup(t.Context(), target, models.ModelSpec{}, fixture(page), func(_ context.Context, sys, prompt string) (string, error) {
			if sys == "" || strings.Contains(prompt, "secret") || strings.Contains(prompt, "flash") {
				t.Fatal("unexpected context")
			}
			return result, nil
		})
	}
	ok := `{"row":1,"input":2,"output":3,"currency":"CNY"}`
	q, err := lookup(ok)
	if err != nil || q.Source != "ai" || !strings.Contains(q.Evidence, "GLM-5.3") || *q.CNY.Input != 3 || *q.CNY.Output != 6 {
		t.Fatal(err)
	}
	for _, invalid := range []string{"{}", `{"row":1,"input":3,"output":2,"currency":"CNY"}`, strings.Replace(ok, "CNY", "USD", 1), strings.Replace(ok, "2", "50", 1), strings.Replace(ok, "3", "2", 1)} {
		if _, err := lookup(invalid); !errors.Is(err, ErrEvidence) {
			t.Fatal("unsupported evidence accepted")
		}
	}
	page = strings.ReplaceAll(page, "百万", "千")
	if _, err := lookup(ok); err == nil {
		t.Fatal("unsupported units accepted")
	}
}
