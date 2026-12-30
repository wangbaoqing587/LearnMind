package service

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"learnmind/internal/models/api"
)

// Adapted from the upstream project internal/handler/initialization.go (MIT).
// Match provider errors locally. Only fixed descriptions and the numeric
// HTTP status may reach a learner, usage history, or a background job.
func hasAny(text string, markers ...string) bool {
	for _, m := range markers {
		if strings.Contains(text, m) {
			return true
		}
	}
	return false
}

func isAuthFailureBody(lower string) bool {
	return hasAny(lower, "api_key_invalid", "api key not valid", "invalid api key", "invalid_api_key",
		"incorrect api key", "unauthorized", "authentication", "invalid token", "invalid_api_token", "无效的令牌", "密钥无效")
}

func classifyConnectionError(err error) (kind string, hint string) {
	var reply *api.HTTPError
	var transport *api.TransportError
	var dns *net.DNSError
	var cert x509.UnknownAuthorityError
	var timeout net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "已停止", "请求已取消。"
	case errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeout) && timeout.Timeout():
		return "连接超时", "请检查网络和服务地址，稍后重试。"
	case errors.As(err, &reply):
		kind, hint = providerError(reply.StatusCode, strings.ToLower(reply.Body))
		return fmt.Sprintf("%s（HTTP %d）", kind, reply.StatusCode), hint
	case errors.As(err, &dns):
		return "域名解析失败", "请核对服务地址的域名和网络设置。"
	case errors.As(err, &cert):
		return "证书验证失败", "请核对服务域名、证书和代理设置。"
	case errors.As(err, &transport):
		return "连接中断", "请检查服务地址、端口和网络连接。"
	default:
		return "模型响应异常", "请核对模型名称、服务地址和接口协议。"
	}
}

func providerError(status int, body string) (kind, hint string) {
	switch status {
	case http.StatusUnauthorized:
		return "认证失败", "请确认密钥由当前服务商签发且仍有效，API 密钥栏只需填写密钥本身。"
	case http.StatusForbidden:
		if hasAny(body, "unsupported_country_region_territory", "country, region", "region not supported") {
			return "地区受限", "服务商未开放当前地区的访问权限。"
		}
		if hasAny(body, "ip_not_allowed", "ip whitelist", "ip allowlist", "ip 白名单") {
			return "来源 IP 受限", "请核对服务商控制台中的 IP 白名单。"
		}
		return "权限不足", "请确认此密钥有权调用所选模型，并检查服务商的访问限制。"
	case http.StatusPaymentRequired:
		return "余额不足", "请核对服务商账户余额和可用额度。"
	case http.StatusTooManyRequests:
		if hasAny(body, "insufficient_quota", "exceeded your current quota", "quota_exceeded", "额度不足", "insufficient balance") {
			return "额度不足", "请检查服务商的账户额度和用量上限。"
		}
		return "请求过于频繁", "请降低调用频率，稍后重试。"
	case http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusNotFound:
		switch {
		case isAuthFailureBody(body):
			return "认证失败", "服务商报告凭据无效，请检查密钥与服务地址是否匹配。"
		case hasAny(body, "model_not_found", "modelnotfound", "model not found", "model does not exist", "model_not_exist", "invalid model", "unknown model", "no such model", "模型不存在") || strings.Contains(body, "model") && strings.Contains(body, "does not exist"):
			return "模型不存在或未开放", "请核对模型 ID 或部署名称，并确认账户已开通该模型。"
		case status == http.StatusNotFound:
			return "接口不存在", "请核对服务商和服务地址，避免重复填写接口路径。"
		case hasAny(body, "max_tokens", "max_completion_tokens", "max_output_tokens"):
			return "输出长度参数不兼容", "请核对服务商、接口协议及模型支持的输出上限。"
		case hasAny(body, "thinking", "reasoning_effort"):
			return "思考参数不兼容", "请确认所选服务商和模型支持当前接口的思考参数。"
		default:
			return "请求参数无效", "请核对模型 ID、服务地址和接口协议。"
		}
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return "服务响应超时", "请稍后重试，并检查服务商状态。"
	case http.StatusMethodNotAllowed:
		return "接口方法不匹配", "请检查是否填写了 API 服务地址。"
	}
	switch {
	case status >= 300 && status < 400:
		return "服务地址发生跳转", "请直接填写最终 API 地址，以免凭据被转发。"
	case status >= 500:
		return "模型服务暂时不可用", "请检查服务商运行状态，稍后重试。"
	default:
		return "模型请求失败", "请核对服务商、接口地址和模型配置。"
	}
}
