package service

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"learnmind/internal/models"
	"learnmind/internal/models/client"
	modelruntime "learnmind/internal/models/runtime"
	"learnmind/internal/types"
)

func TestProviderCredentialsAndLegacyModel(t *testing.T) {
	store := newTestStore(t)
	s, _ := register(t, store, "private-catalog@example.invalid")
	prepare := func(m Model, prior Model, key, secondary string) (Model, error) {
		mt, _ := models.ParseModelType(m.Kind)
		vendor, err := m.selectProvider(mt)
		if err != nil {
			return m, err
		}
		return m, s.prepareCredentials(&m, prior, ModelRequest{Key: key, SecondaryKey: secondary}, vendor, mt)
	}
	base := Model{Kind: "chat", Name: "example", Provider: "aliyun", URL: "https://example.invalid/v1"}
	first, err := prepare(base, Model{}, "private-catalog-key", "")
	success(t, err)
	expect(t, first.HasKey && first.Secret != "" && first.Secret != "private-catalog-key", "credential not sealed")
	same, err := prepare(base, first, "", "")
	success(t, err)
	expect(t, same.Secret == first.Secret, "unchanged endpoint lost saved key")
	for _, change := range []func(*Model){
		func(m *Model) { m.Provider = "deepseek" },
		func(m *Model) { m.URL += "/other" },
		func(m *Model) { m.Kind = "embedding" },
	} {
		other := base
		change(&other)
		_, err := prepare(other, first, "", "")
		expect(t, err != nil, "reused key after changing provider, URL or capability")
	}
	legacy := first
	legacy.Catalog = false
	legacy.Provider = "anthropic"
	conn, err := s.modelConnection(legacy)
	success(t, err)
	req := &http.Request{Header: make(http.Header)}
	conn.endpoint.Auth(req, nil)
	expect(t, conn.resolved.Vendor.ID == "generic" && req.Header.Get("Authorization") == "Bearer private-catalog-key", "legacy provider label changed auth")
	base.Provider = "generic"
	fresh, err := prepare(base, legacy, "", "")
	success(t, err)
	expect(t, fresh.Secret == first.Secret, "migration lost original credential")
	bad := []Model{
		{Kind: "embedding", Provider: "deepseek"},
		{Kind: "chat", Provider: "unknown"},
		{Kind: "rerank", Provider: "lkeap", URL: "https://example.invalid"},
		{Kind: "rerank", Provider: "lkeap", Extra: map[string]string{"region": "invalid"}},
		{Kind: "rerank", Provider: "lkeap", Extra: map[string]string{"secret_key": "forbidden"}},
		{Kind: "chat", Provider: "generic", Extra: map[string]string{"api": "unsupported"}},
	}
	for _, m := range bad {
		_, err := prepare(m, Model{}, "secret-id", "secret-key")
		expect(t, err != nil, "invalid provider or extra fields", m.Provider)
	}
	pair := Model{Kind: "rerank", Provider: "lkeap", Name: "lke-reranker-base"}
	_, err = prepare(pair, Model{}, "secret-id", "")
	expect(t, err != nil, "missing secondary credential")
	saved, err := prepare(pair, Model{}, "private-client-id", "private-client-secret")
	success(t, err)
	saved.Record = s.NewRecord()
	saved.Enabled = true
	success(t, s.DB.Create(&saved).Error)
	stored, err := s.model("rerank")
	success(t, err)
	expect(t, stored.Extra["region"] == "ap-guangzhou" && stored.HasSecondaryKey && stored.SecondarySecret != "private-client-secret", "paired credentials storage")
	restored, err := prepare(pair, stored, "", "")
	success(t, err)
	conn, err = s.modelConnection(restored)
	success(t, err)
	expect(t, conn.credentials.APIKey == "private-client-id" && conn.credentials.AppSecret == "private-client-secret", "saved credentials not usable")
	workspace, err := s.Snapshot()
	success(t, err)
	b, err := json.Marshal(workspace.Models)
	success(t, err)
	for _, value := range []string{"private-client-id", "private-client-secret", stored.Secret, stored.SecondarySecret} {
		expect(t, value != "" && !strings.Contains(string(b), value), "credential leaked in workspace")
	}
}

func TestAllCatalogClientsConstructOffline(t *testing.T) {
	s, _ := register(t, newTestStore(t), "offline-catalog@example.invalid")
	for _, kind := range []string{"chat", "embedding", "rerank"} {
		mt, _ := models.ParseModelType(kind)
		for _, p := range modelruntime.ListByType(mt) {
			names := []string{"local-fixture"}
			for _, m := range p.ModelsByType(mt) {
				names = append(names, m.ID)
			}
			for _, name := range names {
				m := Model{Kind: kind, Name: name, Provider: p.ID}
				_, err := m.selectProvider(mt)
				success(t, err)
				m.URL = strings.ReplaceAll(m.URL, "{resource}", "example")
				if m.URL == "" {
					m.URL = "https://example.invalid/v1"
				}
				err = s.prepareCredentials(&m, Model{}, ModelRequest{Key: "id-test", SecondaryKey: "secret-test"}, p, mt)
				success(t, err)
				conn, err := s.modelConnection(m)
				if err != nil {
					t.Errorf("%s %s %s: %v", kind, p.ID, name, err)
					continue
				}
				switch mt {
				case types.ModelTypeKnowledgeQA:
					_, err = client.NewChat(conn.resolved, conn.endpoint)
				case types.ModelTypeEmbedding:
					_, err = client.NewEmbedder(conn.resolved, conn.endpoint)
				case types.ModelTypeRerank:
					_, err = client.NewReranker(conn.resolved, conn.endpoint, conn.credentials, m.Extra)
				}
				if err != nil {
					t.Errorf("%s %s %s: %v", kind, p.ID, name, err)
				}
			}
		}
	}
}

func TestProviderSwitchIntegration(t *testing.T) {
	url := os.Getenv("LEARNMIND_TEST_API")
	if url == "" {
		t.Skip("requires loopback fixture")
	}
	store := newTestStore(t)
	s, _ := register(t, store, "switch-provider@example.invalid")
	req := ModelRequest{Model: Model{Kind: "chat", Provider: "aliyun", Name: "fixture", URL: url}, Action: "enable", Key: "sample-key"}
	success(t, s.Configure(req))
	req.Key = ""
	req.Action = "test"
	success(t, s.Configure(req))
	req.Provider = "deepseek"
	expect(t, s.Configure(req) != nil, "different provider reused secret")
	req.Key = "sample-key"
	success(t, s.Configure(req))
	m, err := s.model("chat")
	success(t, err)
	expect(t, m.Provider == "aliyun", "test saved a draft")
	req.Action = "enable"
	success(t, s.Configure(req))
	m, err = s.model("chat")
	success(t, err)
	expect(t, m.Provider == "deepseek" && m.Catalog, "enable did not switch provider")
	second, _ := register(t, store, "switch-another@example.invalid")
	req.Key = ""
	expect(t, second.Configure(req) != nil, "different account reused secret")
	req.Provider = "retired-provider"
	expect(t, s.Configure(req) != nil, "removed provider must not fall back to generic")
	req.Provider = "generic"
	success(t, s.Configure(req))
	m, err = s.model("chat")
	success(t, err)
	expect(t, !m.HasKey && !m.HasSecondaryKey && m.SecondarySecret == "" && m.Secret == "", "secret persisted on generic")
}
