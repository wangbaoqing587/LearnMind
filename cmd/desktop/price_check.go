//go:build desktopcheck

package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"learnmind/internal/models/api"
)

// The WebKit check exercises the real application and protocol clients. Keep
// pricing pages and all provider responses local, even on a connected Mac.
type priceFixture struct{ local http.RoundTripper }

func init() {
	os.Setenv("SSRF_WHITELIST_EXTRA", "api.deepseek.com,open.bigmodel.cn,dashscope.aliyuncs.com")
	api.HTTPClient.Transport = priceFixture{api.HTTPClient.Transport}
}

func (f priceFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Hostname() == "127.0.0.1" {
		return f.local.RoundTrip(req)
	}
	var body string
	if req.Method == "GET" && req.Header.Get("Authorization") != "" {
		return nil, errors.New("credentials sent to price source")
	}
	switch req.URL.Hostname() {
	case "api-docs.deepseek.com":
		body = `<table><tr><td>模型</td><td>deepseek-flash</td></tr>
 <tr><td>百万tokens输入（缓存命中）</td><td>空闲时段</td><td>0.02元</td></tr>
 <tr><td>高峰时段</td><td>0.04元</td></tr>
 <tr><td>百万tokens输入（缓存未命中）</td><td>空闲时段</td><td>1元</td></tr>
 <tr><td>高峰时段</td><td>2元</td></tr>
 <tr><td>百万tokens输出</td><td>空闲时段</td><td>4元</td></tr>
 <tr><td>高峰时段</td><td>8元</td></tr></table>
 北京时间周一至周五（不含中国法定节假日）9:00 - 12:00、14:00 - 18:00 为高峰时段`
	case "help.aliyun.com":
		if req.URL.Path != "/zh/model-studio/qwen3-rerank" {
			return nil, errors.New("unexpected detail URL")
		}
		body = `<h1>qwen3-rerank</h1><h2>模型价格</h2>
 <h4>华北2（北京）</h4><table><tr><th>计费项</th><th>价格（元）</th><th>单位</th></tr>
 <tr><td>文本输入</td><td>0.5</td><td>每百万 tokens</td></tr></table>
 <h4>新加坡</h4><table><tr><th>计费项</th><th>价格（元）</th><th>单位</th></tr>
 <tr><td>文本输入</td><td>0.749</td><td>每百万 tokens</td></tr></table>`
	case "dashscope.aliyuncs.com":
		if req.Header.Get("Authorization") != "Bearer fixture-price" {
			return nil, errors.New("missing reranker test credential")
		}
		body = `{"output":{"results":[{"index":0,"relevance_score":0.98}]},"usage":{"total_tokens":2000}}`
	case "docs.bigmodel.cn":
		body = `<table><tr><th>模型</th><th>输入单价（元/百万 Tokens）</th><th>输出单价（元/百万 Tokens）</th><th>缓存命中（元/百万 Tokens）</th></tr>
 <tr><td>GLM-5.3</td><td>8</td><td>28</td><td>2</td></tr></table>`
	case "api.deepseek.com", "open.bigmodel.cn":
		if req.Header.Get("Authorization") != "Bearer fixture-price" {
			return nil, errors.New("missing test credential")
		}
		body = `{"id":"price","choices":[{"index":0,"message":{"role":"assistant","content":"{\"row\":1,\"input\":2,\"output\":3,\"cached\":4,\"currency\":\"CNY\"}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1000,"completion_tokens":500,"total_tokens":1500,"prompt_cache_hit_tokens":800,"prompt_cache_miss_tokens":200}}`
	default:
		return nil, errors.New("unexpected external request in price check")
	}
	return &http.Response{Request: req, StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}
