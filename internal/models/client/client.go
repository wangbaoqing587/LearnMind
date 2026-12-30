// Adapted from the upstream project internal/models/chat/chat.go,
// embedding/protocol.go and rerank/reranker.go (MIT). See licenses/ThirdPartyNotices.txt.
// Package client builds the protocol chosen by the local provider catalog.
package client

import (
	"context"
	"fmt"

	"learnmind/internal/models/api"
	"learnmind/internal/models/api/anthropicmessages"
	"learnmind/internal/models/api/arkembeddings"
	"learnmind/internal/models/api/cohererank"
	"learnmind/internal/models/api/dashscopeembeddings"
	"learnmind/internal/models/api/dashscoperank"
	"learnmind/internal/models/api/googleembeddings"
	"learnmind/internal/models/api/googlegenai"
	"learnmind/internal/models/api/nimrerank"
	"learnmind/internal/models/api/openaicompletions"
	"learnmind/internal/models/api/openaiembeddings"
	"learnmind/internal/models/api/openairesponses"
	"learnmind/internal/models/api/pineconerank"
	"learnmind/internal/models/api/teirank"
	"learnmind/internal/models/api/tencentlkeap"
	"learnmind/internal/models/api/volcengineknowledge"
	modelruntime "learnmind/internal/models/runtime"
	"learnmind/internal/types"
)

type Chat interface {
	Chat(context.Context, []api.Message, *api.Options) (*types.ChatResponse, error)
	ChatStream(context.Context, []api.Message, *api.Options) (<-chan types.StreamResponse, error)
}

func NewChat(resolved *modelruntime.Resolved, endpoint api.Endpoint) (Chat, error) {
	switch resolved.API {
	case api.APIOpenAICompletions:
		return openaicompletions.New(openaicompletions.Config{
			Endpoint:       endpoint,
			Settings:       resolved.OpenAICompletions,
			ThinkingLevels: resolved.ThinkingLevels,
			Reasoning:      resolved.Spec.Reasoning,
		}), nil
	case api.APIOpenAIResponses:
		return openairesponses.New(openairesponses.Config{
			Endpoint:       endpoint,
			Settings:       resolved.OpenAIResponses,
			ThinkingLevels: resolved.ThinkingLevels,
			Reasoning:      resolved.Spec.Reasoning,
		}), nil
	case api.APIAnthropicMessages:
		return anthropicmessages.New(anthropicmessages.Config{
			Endpoint:       endpoint,
			Settings:       resolved.AnthropicMessages,
			ThinkingLevels: resolved.ThinkingLevels,
			Reasoning:      resolved.Spec.Reasoning,
		}), nil
	case api.APIGoogleGenerativeAI:
		return googlegenai.New(googlegenai.Config{
			Endpoint:       endpoint,
			Settings:       resolved.GoogleGenerativeAI,
			ThinkingLevels: resolved.ThinkingLevels,
			Reasoning:      resolved.Spec.Reasoning,
		}), nil
	default:
		return nil, fmt.Errorf("unsupported chat api %q for provider %s", resolved.API, resolved.Vendor.ID)
	}
}

func NewEmbedder(resolved *modelruntime.Resolved, endpoint api.Endpoint) (api.Embedder, error) {
	settings := resolved.Embeddings
	var client api.Embedder
	switch resolved.EmbeddingAPI {
	case api.EmbeddingOpenAI:
		client = openaiembeddings.New(openaiembeddings.Config{
			Endpoint: endpoint, Settings: settings,
		})
	case api.EmbeddingDashScope:
		client = dashscopeembeddings.New(dashscopeembeddings.Config{
			Endpoint: endpoint, Settings: settings,
		})
	case api.EmbeddingArk:
		client = arkembeddings.New(arkembeddings.Config{
			Endpoint: endpoint, Settings: settings,
		})
	case api.EmbeddingGoogle:
		client = googleembeddings.New(googleembeddings.Config{
			Endpoint: endpoint, Settings: settings,
		})
	default:
		return nil, fmt.Errorf("unsupported embedding api %q for provider %s", resolved.EmbeddingAPI, resolved.Vendor.ID)
	}
	return &protocolEmbedder{inner: client, settings: settings, modelName: resolved.RemoteModel}, nil
}

func NewReranker(resolved *modelruntime.Resolved, endpoint api.Endpoint, creds api.Credentials, extra map[string]string) (api.Reranker, error) {
	var client api.Reranker
	var err error
	switch resolved.RerankAPI {
	case api.RerankCohere:
		client = cohererank.New(cohererank.Config{Endpoint: endpoint, Settings: resolved.Rerank})
	case api.RerankDashScope:
		client = dashscoperank.New(dashscoperank.Config{Endpoint: endpoint, Settings: resolved.Rerank})
	case api.RerankNIM:
		client = nimrerank.New(nimrerank.Config{Endpoint: endpoint, Settings: resolved.Rerank})
	case api.RerankPinecone:
		client = pineconerank.New(pineconerank.Config{Endpoint: endpoint, Settings: resolved.Rerank})
	case api.RerankTEI:
		client = teirank.New(teirank.Config{Endpoint: endpoint, Settings: resolved.Rerank})
	case api.RerankTencentLKEAP:
		client, err = tencentlkeap.New(tencentlkeap.Config{
			SecretID: creds.APIKey, SecretKey: creds.AppSecret, Region: extra["region"], Model: resolved.RemoteModel,
		})
	case api.RerankVolcengineKnowledge:
		client, err = volcengineknowledge.New(volcengineknowledge.Config{
			AccessKey: creds.APIKey, SecretKey: creds.AppSecret, Region: extra["region"], Instruction: extra["instruction"],
			Model: resolved.RemoteModel, BaseURL: resolved.BaseURL, Client: endpoint.Client,
		})
	default:
		return nil, fmt.Errorf("unsupported rerank api %q for provider %s", resolved.RerankAPI, resolved.Vendor.ID)
	}
	if err != nil {
		return nil, err
	}
	return &protocolReranker{inner: client, settings: resolved.Rerank, modelName: resolved.RemoteModel}, nil
}
