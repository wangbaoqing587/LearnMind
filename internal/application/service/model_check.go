package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"learnmind/internal/models/api"
	"learnmind/internal/models/client"
)

// Adapted from the upstream project internal/handler/initialization.go,
// checkChatModelConnection (MIT). Use the same catalog, auth and protocol as
// normal learning requests, with a separate, bounded connectivity probe.
func (s Session) checkModelConnection(m Model) error {
	ctx, cancel := context.WithTimeout(s.Context, 30*time.Second)
	defer cancel()
	s.Context = ctx
	switch m.Kind {
	case "chat":
		return s.checkChatModelConnection(m)
	case "embedding":
		_, err := s.embed(m, []string{"hello"}, api.EmbedDocument)
		return err
	case "rerank":
		_, err := s.rank(m, "ping", []string{"pong"})
		return err
	default:
		return Problem("未知模型用途")
	}
}

func (s Session) checkChatModelConnection(m Model) error {
	if err := s.allowed(); err != nil {
		return err
	}
	conn, err := s.modelConnection(m)
	if err != nil {
		return err
	}
	chat, err := client.NewChat(conn.resolved, conn.endpoint)
	if err != nil {
		return Problem("生成模型协议不可用")
	}
	messages := []api.Message{{Role: "user", Content: "test"}}
	options := &api.Options{MaxTokens: 1, Thinking: api.Ptr(false)}
	// Responses requires max_output_tokens >= 16.
	if conn.resolved.API == api.APIOpenAIResponses {
		options.MaxTokens = 16
	}
	start := time.Now()
	answer, err := chat.Chat(s.Context, messages, options)
	// Some gateways reject a one-token probe instead of returning finish_reason
	// "length". An arbitrary 400 is not evidence that a model works.
	if options.MaxTokens == 1 && probeBudgetRejected(err) && s.Context.Err() == nil {
		_ = s.measure(m, "连接测试", start, Usage{Quality: "unknown"}, err)
		start = time.Now()
		options.MaxTokens = 16
		answer, err = chat.Chat(s.Context, messages, options)
	}
	counts := Usage{Quality: "unknown"}
	if err == nil {
		if answer == nil || (answer.Content == "" && answer.ReasoningContent == "" && answer.FinishReason != "length" && answer.FinishReason != "max_tokens") {
			err = errors.New("empty model probe response")
		} else {
			counts = usageCounts(answer.Usage, "test", answer.Content+answer.ReasoningContent)
		}
	}
	return s.measure(m, "连接测试", start, counts, err)
}

func probeBudgetRejected(err error) bool {
	var reply *api.HTTPError
	if !errors.As(err, &reply) || reply.StatusCode != http.StatusBadRequest {
		return false
	}
	b := strings.ToLower(reply.Body)
	if isAuthFailureBody(b) || hasAny(b, "model_not_found", "permission", "forbidden", "insufficient_quota") {
		return false
	}
	return strings.Contains(b, "max_tokens or model output limit was reached") ||
		(hasAny(b, "max_tokens", "max_completion_tokens", "max_output_tokens") &&
			hasAny(b, "too small", "below the minimum", "at least 16", "minimum value is 16", "greater than or equal to 16", "expected a value >= 16"))
}
