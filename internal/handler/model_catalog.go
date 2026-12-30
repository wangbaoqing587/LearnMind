// Adapted from upstream internal/handler/model_catalog.go (MIT). See licenses/ThirdPartyNotices.txt.
package handler

import (
	"encoding/base64"
	"net/http"

	"github.com/gin-gonic/gin"
	"learnmind/internal/models"
	"learnmind/internal/models/api"
	"learnmind/internal/models/pricing"
	"learnmind/internal/models/providers"
	modelruntime "learnmind/internal/models/runtime"
	"learnmind/internal/types"
)

// ModelProviderDTO is the vendor definition the model editor renders from.
// Everything the UI shows for a vendor (name, icon, URLs, extra fields,
// catalog models, thinking capabilities) comes from here; the frontend keeps
// no vendor table of its own.
type ModelProviderDTO struct {
	PricePage    string            `json:"pricePage,omitempty"`
	Value        string            `json:"value" extensions:"x-agent=provider"`
	Label        string            `json:"label" extensions:"x-agent"`
	Labels       map[string]string `json:"labels,omitempty"`
	Description  string            `json:"description" extensions:"x-agent,x-agent-detail"`
	Descriptions map[string]string `json:"descriptions,omitempty"`
	Website      string            `json:"website,omitempty"`
	// Icon is a data: URI (image/svg+xml;base64) ready for <img src>.
	Icon          string                 `json:"icon,omitempty"`
	API           api.API                `json:"api"`
	Auth          providers.AuthStyle    `json:"auth"`
	RequiresAuth  bool                   `json:"requiresAuth" extensions:"x-agent=requires_auth"`
	FixedEndpoint bool                   `json:"fixedEndpoint,omitempty"`
	DefaultURLs   map[string]string      `json:"defaultUrls"`
	ModelTypes    []string               `json:"modelTypes" extensions:"x-agent=model_types"`
	ExtraFields   []providers.ExtraField `json:"extraFields,omitempty"`
	// CredentialLabels rename the primary credential input for the model
	// types that do not take a plain API key (signed rerank APIs).
	CredentialLabels []providers.CredentialLabel `json:"credentialLabels,omitempty"`
	Models           []ModelCatalogEntryDTO      `json:"models,omitempty" extensions:"x-agent,x-agent-detail"`
	Thinking         ProviderThinkingDTO         `json:"thinking"`
	Order            int                         `json:"order"`
}

// ProviderThinkingDTO summarizes how the vendor encodes thinking so the UI
// can explain the reasoning selector.
type ProviderThinkingDTO struct {
	Format string                `json:"format"`
	Levels []api.ReasoningEffort `json:"levels"`
}

// ModelCatalogEntryDTO is one catalog model for the picker.
type ModelCatalogEntryDTO struct {
	ID              string                `json:"id" extensions:"x-agent=model_name"`
	Name            string                `json:"name" extensions:"x-agent=display_name"`
	Type            string                `json:"type" extensions:"x-agent"`
	API             api.API               `json:"api,omitempty"`
	Reasoning       bool                  `json:"reasoning" extensions:"x-agent"`
	Input           []string              `json:"input,omitempty" extensions:"x-agent"`
	ContextWindow   int                   `json:"context_window,omitempty" extensions:"x-agent"`
	MaxOutputTokens int                   `json:"max_output_tokens,omitempty"`
	Dimension       int                   `json:"dimension,omitempty"`
	ThinkingLevels  []api.ReasoningEffort `json:"thinking_levels"`
	Cost            *models.ModelCost     `json:"cost,omitempty"`
	// Source is the vendor page these facts were read from, so the editor can
	// send an operator to the documentation for this exact model.
	Source string `json:"source,omitempty"`
}

// modelTypeToFrontend 将后端 ModelType 转换为前端兼容的字符串
// KnowledgeQA -> chat, Embedding -> embedding, Rerank -> rerank, VLLM -> vllm
func modelTypeToFrontend(mt types.ModelType) string {
	switch mt {
	case types.ModelTypeKnowledgeQA:
		return "chat"
	case types.ModelTypeEmbedding:
		return "embedding"
	case types.ModelTypeRerank:
		return "rerank"
	case types.ModelTypeVLLM:
		return "vllm"
	case types.ModelTypeASR:
		return "asr"
	default:
		return string(mt)
	}
}

func iconDataURI(svg []byte) string {
	if len(svg) == 0 {
		return ""
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)
}

func providerDTO(v *modelruntime.Provider, modelType types.ModelType, includeModels bool) ModelProviderDTO {
	defaultURLs := make(map[string]string, len(v.DefaultBaseURLs))
	for mt, url := range v.DefaultBaseURLs {
		defaultURLs[modelTypeToFrontend(mt)] = url
	}
	modelTypes := make([]string, 0, len(v.ModelTypes))
	for _, mt := range v.ModelTypes {
		modelTypes = append(modelTypes, modelTypeToFrontend(mt))
		// Use the same fallback as runtime resolution. Several ASR vendors
		// share their chat base URL without declaring a separate ASR entry.
		defaultURLs[modelTypeToFrontend(mt)] = v.GetDefaultURL(mt)
	}
	dto := ModelProviderDTO{
		PricePage:     pricing.PricePage(v.ID),
		Value:         v.ID,
		FixedEndpoint: modelType == types.ModelTypeRerank && v.RerankAPI == api.RerankTencentLKEAP,
		Label:         v.Name,
		Labels:        v.Names,
		Description:   v.Description,
		Descriptions:  v.Descriptions,
		Website:       v.Website,
		Icon:          iconDataURI(v.Icon),
		API:           v.API,
		Auth:          v.Auth,
		RequiresAuth:  v.RequiresAuth,
		DefaultURLs:   defaultURLs,
		ModelTypes:    modelTypes,
		ExtraFields:   v.ExtraFields,
		// Passed through raw, like ExtraFields: the editor resolves the
		// locale and the model type, so a new vendor needs no UI change.
		CredentialLabels: v.CredentialLabels,
		Order:            v.Order,
	}
	// Vendor-level thinking summary: resolve an unknown model so only the
	// vendor defaults contribute.
	if resolved, err := v.Resolve(
		modelruntime.Ref{
			Provider: v.ID,
			Model:    "__vendor_default__",
		},
	); err == nil {
		caps := resolved.Capabilities()
		dto.Thinking = ProviderThinkingDTO{Format: caps.ThinkingFormat, Levels: caps.ThinkingLevels}
	}
	if dto.Thinking.Levels == nil {
		dto.Thinking.Levels = []api.ReasoningEffort{}
	}
	if !includeModels {
		return dto
	}
	wanted := []types.ModelType{modelType}
	if modelType == "" {
		wanted = v.ModelTypes
	}
	seen := map[string]bool{}
	for _, mt := range wanted {
		for _, m := range v.ModelsByType(mt) {
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
			entry := ModelCatalogEntryDTO{
				ID:              m.ID,
				Name:            m.DisplayName(),
				Type:            modelTypeToFrontend(m.Type),
				API:             m.API,
				Reasoning:       m.Reasoning,
				Input:           m.Input,
				ContextWindow:   m.ContextWindow,
				MaxOutputTokens: m.MaxOutputTokens,
				Dimension:       m.Dimension,
				Cost:            m.Cost,
				ThinkingLevels:  []api.ReasoningEffort{},
				Source:          m.Source,
			}
			// A vision chat model keeps Type KnowledgeQA (VLM eligibility is
			// derived from Input), so this covers reasoning VLMs too;
			// embedding / rerank / ASR entries have no thinking levels.
			if m.Type == "" || m.Type == "KnowledgeQA" {
				if resolved, err := v.Resolve(modelruntime.Ref{Provider: v.ID, Model: m.ID}); err == nil {
					entry.ThinkingLevels = resolved.Capabilities().ThinkingLevels
				}
			}
			dto.Models = append(dto.Models, entry)
		}
	}
	return dto
}

// ListModelProviders returns only public, embedded metadata. LearnMind
// authenticates the learner on the /models group, without tenant overlays.
func ListModelProviders(c *gin.Context) {
	var backendType types.ModelType
	if modelType := c.Query("model_type"); modelType != "" {
		var ok bool
		backendType, ok = models.ParseModelType(modelType)
		if !ok {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "未知模型用途"})
			return
		}
	}
	var vendors []*modelruntime.Provider
	if backendType != "" {
		vendors = modelruntime.ListByType(backendType)
	} else {
		vendors = modelruntime.List()
	}
	result := make([]ModelProviderDTO, 0, len(vendors))
	for _, v := range vendors {
		result = append(result, providerDTO(v, backendType, true))
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}
