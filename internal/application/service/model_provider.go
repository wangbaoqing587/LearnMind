package service

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"learnmind/internal/models"
	"learnmind/internal/models/api"
	"learnmind/internal/models/providers"
	modelruntime "learnmind/internal/models/runtime"
	"learnmind/internal/types"
	"learnmind/internal/utils"
)

// Free-text labels on pre-catalog rows were never protocol selectors. Even
// a label identical to a provider ID must not silently change authentication.
func (m Model) providerID() string {
	if !m.Catalog {
		return providers.GenericID
	}
	return m.Provider
}

func (m *Model) selectProvider(kind types.ModelType) (*modelruntime.Provider, error) {
	id := strings.TrimSpace(m.Provider)
	if id == "" || id == "OpenAI 兼容" {
		id = providers.GenericID
	}
	v, ok := modelruntime.Get(id)
	if !ok || !v.SupportsType(kind) {
		return nil, Problem("服务商不支持此模型用途")
	}
	m.Provider, m.Catalog = v.ID, true
	if strings.TrimSpace(m.URL) == "" {
		m.URL = v.GetDefaultURL(kind)
	}
	if kind == types.ModelTypeRerank && v.RerankAPI == api.RerankTencentLKEAP &&
		strings.TrimRight(strings.TrimSpace(m.URL), "/") != v.GetDefaultURL(kind) {
		return nil, Problem("此签名接口仅支持服务商默认地址")
	}
	return v, nil
}

// Only public, declared options may enter the workspace. The secondary
// credential is stored encrypted, outside the public Extra map.
func (s Session) prepareCredentials(m *Model, previous Model, req ModelRequest, v *modelruntime.Provider, kind types.ModelType) error {
	extra := make(map[string]string)
	paired := v.Auth == providers.AuthSigned
	for _, field := range v.ExtraFields {
		if len(field.ModelTypes) > 0 && !slices.Contains(field.ModelTypes, kind) {
			continue
		}
		if field.Secret || field.Type == "password" {
			paired = true
			continue
		}
		value := strings.TrimSpace(m.Extra[field.Key])
		if value == "" {
			value = field.Default
		}
		if value == "" && !field.Required {
			continue
		}
		if value == "" || len(value) > 2048 || strings.ContainsAny(value, "\r\n") {
			return Problem("请检查服务商的附加参数")
		}
		switch field.Type {
		case "select":
			if !slices.ContainsFunc(field.Options, func(o providers.ExtraFieldOption) bool { return value == o.Value }) {
				return Problem("无效的服务商选项")
			}
		case "number":
			if n, err := strconv.Atoi(value); err != nil || n < 1 {
				return Problem("请填写正整数")
			}
		}
		extra[field.Key] = value
	}
	for k := range m.Extra {
		if _, ok := extra[k]; !ok && strings.TrimSpace(m.Extra[k]) != "" {
			return Problem("服务商配置包含不支持的参数")
		}
	}
	m.Extra = extra
	same := previous.URL == m.URL && previous.providerID() == m.Provider && previous.Kind == m.Kind
	encrypt := func(input, stored string) (string, error) {
		input = strings.TrimSpace(input)
		if input == "" && same {
			return stored, nil
		}
		return utils.EncryptAESGCMAlways(input, s.key)
	}
	// Users sometimes paste the entire Authorization value. AuthFunc already
	// supplies the Bearer scheme. Never rewrite signed IDs or raw header keys.
	key := strings.TrimSpace(req.Key)
	if v.Auth == providers.AuthBearer && !paired && key != "" {
		if len(key) >= 7 && strings.EqualFold(key[:7], "Bearer ") {
			key = strings.TrimSpace(key[7:])
		}
		if strings.EqualFold(key, "Bearer") || strings.ContainsAny(key, " \t\r\n") {
			return Problem("API 密钥格式有误，请只填写密钥本身")
		}
	}
	var err error
	if m.Secret, err = encrypt(key, previous.Secret); err != nil {
		return err
	}
	m.SecondarySecret = ""
	if paired {
		if m.SecondarySecret, err = encrypt(req.SecondaryKey, previous.SecondarySecret); err != nil {
			return err
		}
		if m.Secret == "" || m.SecondarySecret == "" {
			return Problem("请填写服务商要求的两项凭据")
		}
	}
	m.HasKey, m.HasSecondaryKey = m.Secret != "", m.SecondarySecret != ""
	if v.RequiresAuth && !m.HasKey {
		return Problem("请填写服务商要求的密钥")
	}
	return nil
}

type modelConnection struct {
	resolved    *modelruntime.Resolved
	endpoint    api.Endpoint
	credentials api.Credentials
}

// Connection tests and all learning features use the same runtime and
// credentials. The public catalog never holds a learner's connection data.
func (s Session) modelConnection(m Model) (modelConnection, error) {
	var conn modelConnection
	kind, ok := models.ParseModelType(m.Kind)
	if !ok {
		return conn, Problem("未知模型用途")
	}
	v, ok := modelruntime.Get(m.providerID())
	if !ok || !v.SupportsType(kind) {
		return conn, Problem("请重新选择模型服务商")
	}
	key, err := utils.DecryptAESGCM(m.Secret, s.key)
	if err != nil {
		return conn, Problem("密钥不可读，请重新配置")
	}
	secondary, err := utils.DecryptAESGCM(m.SecondarySecret, s.key)
	if err != nil {
		return conn, Problem("密钥不可读，请重新配置")
	}
	if err = v.ValidateConfig(&providers.Config{Provider: v.ID, ModelName: m.Name, ModelID: m.ID, ModelType: kind, BaseURL: m.URL, APIKey: key, Extra: m.Extra}); err != nil {
		return conn, Problem("请核对服务商、模型名称、地址及凭据")
	}
	resolved, err := v.Resolve(modelruntime.Ref{Provider: v.ID, Model: m.Name, BaseURL: m.URL, ModelType: kind, Extra: m.Extra})
	if err != nil {
		return conn, Problem("请检查模型协议和服务商参数")
	}
	conn.resolved = resolved
	conn.credentials = api.Credentials{APIKey: key, AppSecret: secondary}
	if v.Auth == providers.AuthSigned {
		conn.credentials.AppID = key
		conn.credentials.APIKey = ""
	}

	// A redirect must not forward an API key or a vendor-specific signature.
	httpClient := *api.HTTPClient
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if kind == types.ModelTypeEmbedding || kind == types.ModelTypeRerank {
		seconds := resolved.Embeddings.RequestTimeout
		if kind == types.ModelTypeRerank {
			seconds = resolved.Rerank.RequestTimeout
		}
		if seconds <= 0 {
			seconds = 60
		}
		httpClient.Timeout = time.Duration(seconds) * time.Second
	}
	conn.endpoint, err = resolved.Endpoint(kind, modelruntime.Connection{
		ModelID: m.ID, Credentials: conn.credentials, Extra: m.Extra, Client: &httpClient,
	})
	if err != nil {
		return conn, Problem("请检查服务商的鉴权配置")
	}
	if conn.endpoint.URL != "" && !api.SameURLOrigin(conn.endpoint.URL, m.URL) {
		return conn, Problem("接口地址与已配置的服务地址不一致")
	}
	return conn, nil
}
