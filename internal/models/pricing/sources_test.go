package pricing

import (
	"context"
	"errors"
	"learnmind/internal/models"
	"strings"
	"testing"
)

const qwenDetailURL = "https://help.aliyun.com/zh/model-studio/qwen3-rerank"
const qwenPage = `<h1>qwen3-rerank</h1><h2>模型价格</h2>
<h4>新加坡</h4><table><tr><th>计费项</th><th>价格（元）</th><th>单位</th></tr><tr><td>文本输入</td><td>0.749</td><td>每百万 tokens</td></tr></table>
<h4>华北<span></span>2（北京）</h4><table><tr><th>计费项</th><th>价格（元）</th><th>单位</th></tr>
<tr><td>文本输入</td><td>0.5</td><td>每百万<span></span> tokens</td></tr></table>`
const summaryPage = `<h4>华北2（北京）</h4>
<table><tr><th>模型 ID</th><th>输入单价（每百万Token）</th><th>免费额度</th></tr>
<tr><td>qwen3-vl-rerank</td><td>文本输入：1元 图片输入：2元</td><td>10万Token</td></tr>
<tr><td>qwen3-rerank</td><td>文本输入：0.5 元</td><td>无</td></tr></table>
<h4>新加坡</h4><table><tr><th>模型 ID</th><th>服务部署范围</th><th>输入单价（每百万 Token）</th></tr>
<tr><td>qwen3-rerank</td><td>国际</td><td>0.749元</td></tr></table>`

func TestQwenRerankSummaryAndDetail(t *testing.T) {
	target := Target{Provider: "aliyun", Kind: "rerank", Name: "qwen3-rerank"}
	spec := models.ModelSpec{ID: target.Name, Source: "https://help.aliyun.com/zh/model-studio/text-rerank-api"}
	for _, test := range []struct{ source, body string }{
		{qwenDetailURL, qwenPage}, {PricePage("aliyun"), summaryPage},
	} {
		for _, ai := range []bool{true, false} {
			calls := 0
			var extract Extractor
			if ai {
				extract = func(_ context.Context, _, prompt string) (string, error) {
					calls++
					if !strings.Contains(prompt, "北京") || strings.Contains(prompt, "0.749") {
						t.Fatal("region not bound to default route")
					}
					return `{"row":1,"input":2,"output":0,"cached":0,"currency":"CNY"}`, nil
				}
			}
			q, err := Lookup(t.Context(), target, spec, func(_ context.Context, url string) ([]byte, error) {
				if url == test.source {
					return []byte(test.body), nil
				}
				return nil, ErrNetwork
			}, extract)
			if err != nil || q.SourceURL != test.source || *q.CNY.Input != .5 || q.CNY.Output != nil || !strings.Contains(q.Evidence, "北京") || !strings.Contains(q.Evidence, target.Name) || calls > 1 || ai != (q.Source == "ai") {
				t.Fatalf("%+v %v", q, err)
			}
		}
	}
}

func TestOfficialSourceDiscoveryAndRestrictions(t *testing.T) {
	target := Target{Provider: "zhipu", Name: "test-chat", Kind: "chat"}
	official := "https://docs.bigmodel.cn/cn/guide/models/text/test-chat"
	data := `<table><tr><th>模型</th><th>输入（元/百万 Token）</th><th>输出（元/百万 Token）</th></tr>
 <tr><td>test-chat</td><td>2</td><td>5</td></tr></table>`
	read := func(_ context.Context, source string) ([]byte, error) {
		switch source {
		case PricePage(target.Provider):
			return []byte(`<a href="https://example.invalid/test-chat">untrusted</a><a href="/cn/guide/models/text/test-chat#billing">官方模型</a>`), nil
		case official:
			return []byte(data), nil
		}
		t.Fatal("unexpected source", source)
		return nil, nil
	}
	ai := func(_ context.Context, _, _ string) (string, error) {
		return `{"row":1,"input":2,"output":3,"currency":"CNY"}`, nil
	}
	for _, src := range []string{"https://help.aliyun.com/zh/model-studio/test-chat", official} {
		q, err := Lookup(t.Context(), target, models.ModelSpec{ID: target.Name, Source: src}, read, ai)
		if err != nil || q.SourceURL != official || *q.CNY.Output != 5 {
			t.Fatal(q, err)
		}
	}
	for _, bad := range []string{"http://docs.bigmodel.cn/cn/guide/test-chat", "https://user@docs.bigmodel.cn/cn/guide/test-chat", official + "?token=abc", official + "/../other", "https://docs.bigmodel.cn.example.invalid/cn/guide/test-chat", "https://docs.bigmodel.cn/account", qwenDetailURL} {
		_, err := LookupWithPage(t.Context(), target, models.ModelSpec{}, func(context.Context, string) ([]byte, error) { t.Fatal("invalid page fetched"); return nil, nil }, ai, bad)
		if !errors.Is(err, ErrPage) {
			t.Fatal("invalid page accepted", bad)
		}
	}
}

func TestExplicitPageFailsClosed(t *testing.T) {
	target := Target{Provider: "aliyun", Kind: "rerank", Name: "qwen3-rerank"}
	for _, bad := range []string{strings.ReplaceAll(qwenPage, "百万", "千"), strings.ReplaceAll(qwenPage, "qwen3-rerank", "qwen3-rerank-lite"), strings.ReplaceAll(qwenPage, "文本输入", "图片输入"), strings.ReplaceAll(qwenPage, "华北<span></span>2（北京）", "新加坡"), strings.ReplaceAll(qwenPage, "每百万", "每次")} {
		reads := 0
		_, err := LookupWithPage(t.Context(), target, models.ModelSpec{}, func(_ context.Context, source string) ([]byte, error) {
			reads++
			if source != qwenDetailURL {
				t.Fatal("unexpected page")
			}
			return []byte(bad), nil
		}, func(context.Context, string, string) (string, error) {
			t.Fatal("no evidence should not incur AI charge")
			return "", nil
		}, qwenDetailURL+"#模型价格")
		if !errors.Is(err, ErrEvidence) || reads != 1 {
			t.Fatal(reads, err)
		}
	}
}

func TestChatDetailPriceRows(t *testing.T) {
	page := `<h1>qwen3.8-max</h1><h4>华北2（北京）</h4><table><tr><th>计费项</th><th>价格（元）</th><th>单位</th></tr>
<tr><td>输入</td><td>12</td><td>每百万 tokens</td></tr>
<tr><td>输出</td><td>36</td><td>每百万 tokens</td></tr>
<tr><td>输入（缓存命中）</td><td>1.5</td><td>每百万 tokens</td></tr>
<tr><td>输入（Batch File）</td><td>6</td><td>每百万 tokens</td></tr></table>`
	target := Target{Name: "qwen3.8-max", Provider: "aliyun", Kind: "chat"}
	q, err := Lookup(t.Context(), target, models.ModelSpec{ID: target.Name}, fixture(page), func(_ context.Context, _, input string) (string, error) {
		if strings.Contains(input, "Batch") {
			t.Fatal("batch price passed to model")
		}
		return `{"row":1,"input":1,"output":2,"cached":3,"currency":"CNY"}`, nil
	})
	if err != nil || *q.CNY.Input != 12 || *q.CNY.Output != 36 || *q.CNY.Cached != 1.5 || !strings.Contains(q.Evidence, "输入（缓存命中） | 1.5") {
		t.Fatal(q, err)
	}
}
