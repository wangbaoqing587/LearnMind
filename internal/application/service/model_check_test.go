package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"learnmind/internal/models/api"
)

type modelTransport func(*http.Request) (*http.Response, error)

func (f modelTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// Exercise actual endpoint and request encoding without sending credentials
// to a provider or binding a network port.
func TestChatConnectionProbe(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	s, _ := register(t, newTestStore(t), "model-probe@example.invalid")
	original := api.HTTPClient
	t.Cleanup(func() { api.HTTPClient = original })
	const key = "sk-synthetic-test-only"
	const truncated = `{"choices":[{"message":{"role":"assistant","content":""},"finish_reason":"length"}],"usage":{"total_tokens":3}}`
	const successBody = `{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`
	status, body := 200, truncated
	calls := 0
	expectedLimit := 1
	model := "deepseek-flash"
	api.HTTPClient = &http.Client{Transport: modelTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if _, ok := req.Context().Deadline(); !ok {
			t.Error("unbounded model check")
		}
		if req.Method != "POST" || req.URL.Path != "/v1/chat/completions" || req.Header.Get("Authorization") != "Bearer "+key || len(req.Header.Values("Authorization")) != 1 {
			t.Error("wrong endpoint or authorization")
		}
		var in struct {
			Model       string
			Messages    []struct{ Role, Content string }
			Thinking    struct{ Type string }
			MaxTokens   int `json:"max_tokens"`
			Temperature *float64
			TopP        *float64 `json:"top_p"`
		}
		if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
			t.Fatal(err)
		}
		if in.Model != model || len(in.Messages) != 1 || in.Messages[0].Role != "user" || in.Messages[0].Content != "test" || in.Thinking.Type != "disabled" || in.MaxTokens != expectedLimit || in.Temperature != nil || in.TopP != nil {
			t.Errorf("unexpected probe for %s: %+v", model, in)
		}
		result, code := body, status
		if code == 400 && strings.Contains(result, "output limit was reached") {
			expectedLimit = 16
			status, body = 200, successBody
		}
		return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(result))}, nil
	})}
	req := ModelRequest{Model: Model{Kind: "chat", Provider: "deepseek", URL: "http://127.0.0.1:18096/v1", Name: model, Price: 1}, Action: "enable", Key: "  Bearer " + key + "  "}
	success(t, s.Configure(req))
	initial, err := s.model("chat")
	success(t, err)
	expect(t, initial.Name == model && initial.HasKey && calls == 1, "truncated 200 should be usable")
	model = "deepseek-v4-pro"
	req.Name, req.Key = model, ""
	for _, row := range []struct {
		status     int
		body, kind string
	}{
		{401, `{"error":{"message":"Invalid API key sk-synthetic-test-only"}}`, "认证失败"},
		{403, `{"error":{"message":"forbidden"}}`, "权限不足"},
		{400, `{"error":{"details":[{"reason":"API_KEY_INVALID"}]}}`, "认证失败"},
		{400, `{"error":{"message":"unsupported parameter"}}`, "请求参数无效"},
		{404, `{"error":{"code":"model_not_found"}}`, "模型不存在"},
		{429, `{"error":{"code":"insufficient_quota"}}`, "额度不足"},
		{503, "unavailable", "暂时不可用"},
	} {
		status, body = row.status, row.body
		before := calls
		err = s.Configure(req)
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("HTTP %d", status)) || !strings.Contains(err.Error(), row.kind) || strings.Contains(err.Error(), key) || calls != before+1 {
			t.Fatalf("unexpected result for %d: %v", status, err)
		}
		var usage Usage
		success(t, s.Scope().Where("purpose = ?", "连接测试").Order("created_at DESC").First(&usage).Error)
		expect(t, usage.Status == "failed" && usage.Tokens == 0 && usage.Cost == 0 && strings.Contains(usage.ErrorKind, row.kind) && !strings.Contains(usage.ErrorKind, key), "incorrect usage after failed probe")
	}
	status, body = 200, `{"choices":[{"message":{"content":""},"finish_reason":"stop"}]}`
	expect(t, s.Configure(req) != nil, "malformed 200 enabled a model")
	status, body = 400, `{"error":{"message":"Could not finish because max_tokens or model output limit was reached."}}`
	before := calls
	req.Action = "test"
	success(t, s.Configure(req))
	expect(t, calls == before+2, "one bounded retry expected")
	stored, err := s.model("chat")
	success(t, err)
	expect(t, stored.Name == initial.Name && stored.Secret == initial.Secret && stored.Enabled, "draft or failed check replaced active model")
}

func TestModelErrorsRedactUpstreamContent(t *testing.T) {
	const private = "sensitive-fixture-not-for-display"
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{400, "invalid_api_key", "认证失败"}, {401, "", "认证失败"}, {402, "", "余额不足"}, {403, "", "权限不足"}, {403, "ip_not_allowed", "IP 受限"},
		{404, "", "接口不存在"}, {404, "model not found", "模型不存在"}, {422, "thinking", "思考参数"}, {429, "", "请求过于频繁"}, {429, "insufficient_quota", "额度不足"},
		{400, "max_tokens too small", "输出长度"}, {502, "<html>Bad Gateway</html>", "暂时不可用"}, {504, "", "超时"}, {307, "", "跳转"},
	} {
		err := fmt.Errorf("client: %w", &api.HTTPError{StatusCode: tc.code, Body: tc.body + " " + private})
		kind, hint := classifyConnectionError(err)
		if !strings.Contains(kind, tc.want) || !strings.Contains(kind, fmt.Sprintf("HTTP %d", tc.code)) || strings.Contains(kind+hint, private) {
			t.Fatalf("incorrect diagnostic %d: %s %s", tc.code, kind, hint)
		}
	}
	for _, err := range []error{context.Canceled, context.DeadlineExceeded, &api.TransportError{Err: errors.New(private)}, errors.New(private)} {
		kind, hint := classifyConnectionError(err)
		expect(t, !strings.Contains(kind+hint, private) && hint != "", "transport error leaked")
	}
	for _, code := range []int{400, 401, 403, 429} {
		err := &api.HTTPError{StatusCode: code, Body: "invalid_api_key max_tokens too small"}
		expect(t, !probeBudgetRejected(err), "retry on auth failure")
	}
}
