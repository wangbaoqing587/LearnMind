// Package pricing reads public documents only on a learner's explicit request.
// Provider mapping and exact cost lookup adapted from the upstream project
// scripts/model-catalog/sources.json and scripts/model_catalog_diff.py (MIT).
package pricing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"learnmind/internal/models"
	"learnmind/internal/models/api"
)

const (
	directoryURL = "https://models.dev/api.json"
	routerURL    = "https://openrouter.ai/api/v1/models"
	embeddingURL = "https://openrouter.ai/api/v1/embeddings/models"
	deepSeekURL  = "https://api-docs.deepseek.com/zh-cn/quick_start/pricing/"
	exchangeURL  = "https://api.frankfurter.dev/v1/latest?from=USD&to=CNY"
)

var (
	ErrUnavailable = errors.New("未查到与该渠道、模型和用途匹配的公开 Token 单价，请核对模型 ID 或手动填写")
	ErrPage        = errors.New("请使用该服务商官方文档目录下的 HTTPS 链接，去掉网址参数")
	ErrNetwork     = errors.New("暂时无法读取公开价格，请检查网络或稍后重试")
	ErrExchange    = errors.New("未取得有效的美元兑人民币汇率，请稍后重试或手动填写人民币单价")
	ErrEvidence    = errors.New("无法从官方原文核实该模型的单价或计费条件，请查看官方定价或手动填写")
)

var directories = map[string]string{
	"openai": "openai", "anthropic": "anthropic", "gemini": "google", "zhipu": "zhipuai",
	"aliyun": "alibaba-cn", "volcengine": "volcengine", "moonshot": "moonshotai",
	"minimax": "minimax-cn", "mimo": "xiaomi", "siliconflow": "siliconflow-cn",
	"modelscope": "modelscope", "qiniu": "qiniu-ai", "longcat": "longcat", "novita": "novita-ai",
	"nvidia": "nvidia", "requesty": "requesty", "runcrate": "runcrate",
}

// Rates are per million tokens. Nil and a quoted zero have different meanings.
type Rates struct {
	Input  *float64 `json:"input"`
	Cached *float64 `json:"cache_read"`
	Output *float64 `json:"output"`
}
type Tier struct {
	Above int
	Rates Rates
}
type Quote struct {
	Source, SourceURL string
	Currency          string
	Original, CNY     Rates
	ExchangeRate      float64
	ExchangeDate      string
	Peak              *Rates `json:",omitempty"`
	Tiers             []Tier `json:",omitempty"`
	Evidence          string `json:",omitempty"`
}

type Target struct{ Provider, Kind, Name, URL string }
type Reader func(context.Context, string) ([]byte, error)
type Extractor func(context.Context, string, string) (string, error)

// Public GETs use fixed feeds or validated official documentation URLs.
// They never include learner credentials or follow redirects.
func readPublic(ctx context.Context, source string) ([]byte, error) {
	client := *api.HTTPClient
	client.Timeout = 15 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, ErrNetwork
	}
	req.Header.Set("User-Agent", "LearnMind-model-catalog/1.0")
	res, err := client.Do(req)
	if err != nil {
		return nil, ErrNetwork
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, ErrNetwork
	}
	limit := int64(5 << 20)
	if source == directoryURL {
		limit = 24 << 20
	}
	if source == exchangeURL {
		limit = 4096
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return nil, ErrNetwork
	}
	return raw, nil
}

func (r Rates) valid(kind string) bool {
	if r.Input == nil || (kind == "chat" && r.Output == nil) {
		return false
	}
	for _, n := range []*float64{r.Input, r.Cached, r.Output} {
		if n != nil && (*n < 0 || *n > 100000 || math.IsNaN(*n)) {
			return false
		}
	}
	return true
}

func (r Rates) scale(factor float64) Rates {
	mult := func(n *float64) *float64 {
		if n == nil {
			return nil
		}
		value := *n * factor
		if value > 0 && value < 1e-12 {
			return &value
		}
		return api.Ptr(math.Round(value*1e12) / 1e12)
	}
	return Rates{mult(r.Input), mult(r.Cached), mult(r.Output)}
}

func (q Quote) At(start time.Time, prompt int) Rates {
	if q.Peak != nil && deepSeekPeak(start) {
		return *q.Peak
	}
	rates := q.CNY
	for _, tier := range q.Tiers {
		if prompt > tier.Above {
			rates = tier.Rates
		}
	}
	return rates
}

// Only the published first-party endpoint can use its provider's pricing.
// Third-party gateways have their own tariffs even for identical model IDs.
func (t Target) Matches(defaultURL string) bool {
	if t.Provider == "generic" || t.URL == "" {
		return false
	}
	return t.URL == strings.TrimRight(defaultURL, "/") ||
		(t.Provider == "deepseek" && t.URL == "https://api.deepseek.com") ||
		(t.Provider == "moonshot" && t.URL == "https://api.moonshot.cn/v1")
}

func Lookup(ctx context.Context, t Target, spec models.ModelSpec, read Reader, extract Extractor) (Quote, error) {
	return LookupWithPage(ctx, t, spec, read, extract, "")
}

// LookupWithPage restricts an explicit lookup to the learner's official page.
func LookupWithPage(ctx context.Context, t Target, spec models.ModelSpec, read Reader, extract Extractor, page string) (Quote, error) {
	if page != "" && extract == nil {
		return Quote{}, ErrPage
	}
	if read == nil {
		read = readPublic
	}
	var q Quote
	var err error
	switch {
	case extract != nil:
		q, err = findPrice(ctx, t, spec, read, extract, page)
	case t.Provider == "aliyun" && t.Kind == "rerank":
		q, err = findPrice(ctx, t, spec, read, nil, "")
	case t.Provider == "deepseek" && t.Kind == "chat":
		q, err = deepSeek(ctx, t.Name, read)
	case t.Provider == "openrouter" && t.Kind != "rerank":
		q, err = openRouter(ctx, t, read)
	default:
		if t.Provider == "aliyun" && t.Kind == "embedding" {
			q, err = findPrice(ctx, t, spec, read, nil, "")
			if err == nil || ctx.Err() != nil {
				break
			}
		}
		q, err = directory(ctx, t, read)
		if err != nil && spec.ID == t.Name && spec.Cost != nil && spec.Cost.Input > 0 && !(t.Provider == "moonshot" && t.URL == "https://api.moonshot.cn/v1") {
			c := spec.Cost
			currency := c.Currency
			if currency == "" {
				currency = "USD"
			}
			r := Rates{Input: &c.Input}
			if t.Kind == "chat" {
				if c.Output <= 0 {
					return Quote{}, err
				}
				r.Output = &c.Output
				if c.CacheRead > 0 {
					r.Cached = &c.CacheRead
				}
			}
			q, err = Quote{Source: "builtin", SourceURL: spec.Source, Currency: currency, Original: r}, nil
		}
	}
	if err != nil {
		return Quote{}, err
	}
	if !q.Original.valid(t.Kind) {
		return Quote{}, ErrUnavailable
	}
	switch q.Currency {
	case "USD":
		q.ExchangeRate, q.ExchangeDate, err = exchange(ctx, read)
		if err != nil {
			return Quote{}, err
		}
	case "CNY":
		q.ExchangeRate = 1
	default:
		return Quote{}, ErrUnavailable
	}
	q.CNY = q.Original.scale(q.ExchangeRate)
	if !q.CNY.valid(t.Kind) {
		return Quote{}, ErrUnavailable
	}
	for i, tier := range q.Tiers {
		converted := tier.Rates.scale(q.ExchangeRate)
		if !converted.valid(t.Kind) {
			return Quote{}, ErrUnavailable
		}
		q.Tiers[i].Rates = converted
	}
	return q, nil
}

func exchange(ctx context.Context, read Reader) (float64, string, error) {
	data, err := read(ctx, exchangeURL)
	var fx struct {
		Amount     float64
		Base, Date string
		Rates      struct{ CNY float64 }
	}
	if err != nil || json.Unmarshal(data, &fx) != nil || fx.Amount != 1 || fx.Base != "USD" || fx.Rates.CNY <= 0 || fx.Rates.CNY > 100 {
		return 0, "", ErrExchange
	}
	date, err := time.Parse(time.DateOnly, fx.Date)
	if err != nil || time.Since(date) > 8*24*time.Hour || time.Until(date) > 24*time.Hour {
		return 0, "", ErrExchange
	}
	return fx.Rates.CNY, fx.Date, nil
}
