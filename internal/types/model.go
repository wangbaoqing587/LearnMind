// Adapted from upstream internal/types/model.go (MIT). See licenses/ThirdPartyNotices.txt.
package types

import "encoding/json"

// ModelType represents the type of AI model
type ModelType string

const (
	ModelTypeEmbedding   ModelType = "Embedding"   // Embedding model
	ModelTypeRerank      ModelType = "Rerank"      // Rerank model
	ModelTypeKnowledgeQA ModelType = "KnowledgeQA" // KnowledgeQA model
	ModelTypeVLLM        ModelType = "VLLM"        // VLLM model
	ModelTypeASR         ModelType = "ASR"         // ASR (Automatic Speech Recognition) model
)

// EmbeddingParameters represents the embedding parameters for a model
type EmbeddingParameters struct {
	Dimension                 int  `yaml:"dimension"                   json:"dimension"`
	TruncatePromptTokens      int  `yaml:"truncate_prompt_tokens"      json:"truncate_prompt_tokens"`
	SupportsDimensionOverride bool `yaml:"supports_dimension_override" json:"supports_dimension_override"`
}

type ModelParameters struct {
	BaseURL             string              `yaml:"base_url"             json:"base_url"`
	APIKey              string              `yaml:"api_key"              json:"api_key"`
	InterfaceType       string              `yaml:"interface_type"       json:"interface_type"`
	EmbeddingParameters EmbeddingParameters `yaml:"embedding_parameters" json:"embedding_parameters"`
	ParameterSize       string              `yaml:"parameter_size"       json:"parameter_size"` // Ollama model parameter size (e.g., "7B", "13B", "70B")
	Provider            string              `yaml:"provider"             json:"provider"`       // Provider identifier: openai, aliyun, zhipu, generic
	ExtraConfig         map[string]string   `yaml:"extra_config"         json:"extra_config"`   // Provider-specific configuration
	// CustomHeaders 允许在调用远程模型 API 时附加自定义 HTTP 请求头，
	// 用途类似 Python OpenAI SDK 的 extra_headers 参数，
	// 常见场景包括透传企业网关鉴权信息、追踪 ID、路由标识等。
	// 保留字段（Authorization、api-key、Content-Type、Accept 等）会在运行期被忽略以避免破坏签名/鉴权流程。
	CustomHeaders  map[string]string `yaml:"custom_headers,omitempty" json:"custom_headers,omitempty"`
	SupportsVision bool              `yaml:"supports_vision"      json:"supports_vision"` // Whether the model accepts image/multimodal input
	// ContextWindow is the model's total context window in tokens and
	// MaxOutputTokens the most it emits in one response. Both are provider
	// facts the agent cannot discover but has to act on: the context window is
	// what decides when conversation history gets compacted, and assuming a
	// window larger than the real one means compaction never fires and the
	// provider rejects the request mid-conversation instead. 0 means unknown,
	// which falls back to DefaultMaxContextTokens.
	ContextWindow   int `yaml:"context_window,omitempty"    json:"context_window,omitempty"`
	MaxOutputTokens int `yaml:"max_output_tokens,omitempty" json:"max_output_tokens,omitempty"`
	// MaxConcurrency caps concurrent in-flight BACKGROUND (ingestion /
	// enrichment) calls to THIS specific model, keyed by model ID and shared
	// across all replicas. 0 (the default) means "fall back to the
	// process-wide model.max_concurrency". Interactive user-facing calls are
	// never gated. Only chat / vlm / embedding honour this (see limiter.Gate).
	MaxConcurrency int `yaml:"max_concurrency,omitempty" json:"max_concurrency,omitempty"`
	// 签名认证凭证
	AppID     string `yaml:"app_id,omitempty"     json:"app_id,omitempty"`
	AppSecret string `yaml:"app_secret,omitempty" json:"app_secret,omitempty"` // AES-256 加密存储，实际承载上游 API Key
	// Spec overrides the catalog entry for this row: protocol, capability
	// flags and the flat protocol compat object. Everything omitted is
	// inherited from the vendor catalog (see internal/models/catalog).
	Spec *ModelSpecOverride `yaml:"spec,omitempty" json:"spec,omitempty"`
}

// ModelSpecOverride is the per-row slice of a catalog model entry that an
// operator may pin from the UI or YAML. Compat is the flat protocol-specific
// object decoded by internal/models/runtime/compat.go using the API settings.
type ModelSpecOverride struct {
	API             string             `yaml:"api,omitempty"               json:"api,omitempty"`
	Reasoning       *bool              `yaml:"reasoning,omitempty"         json:"reasoning,omitempty"`
	Input           []string           `yaml:"input,omitempty"             json:"input,omitempty"`
	ContextWindow   int                `yaml:"context_window,omitempty"    json:"context_window,omitempty"`
	MaxOutputTokens int                `yaml:"max_output_tokens,omitempty" json:"max_output_tokens,omitempty"`
	ThinkingLevels  map[string]*string `yaml:"thinking_levels,omitempty"   json:"thinking_levels,omitempty"`
	// Compat is a plain object so it round-trips through both JSON (API,
	// database column) and YAML (builtin_models.yaml).
	Compat map[string]any `yaml:"compat,omitempty" json:"compat,omitempty"`
}

// CompatJSON renders Compat for the catalog decoder; nil when unset.
func (o *ModelSpecOverride) CompatJSON() json.RawMessage {
	if o == nil || len(o.Compat) == 0 {
		return nil
	}
	data, err := json.Marshal(o.Compat)
	if err != nil {
		return nil
	}
	return data
}
