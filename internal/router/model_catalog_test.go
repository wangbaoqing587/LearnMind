package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnmind/internal/application/service"
	"learnmind/internal/handler"
	"learnmind/internal/models"
	"learnmind/internal/models/providers"
	modelruntime "learnmind/internal/models/runtime"
)

func TestModelProviderCatalog(t *testing.T) {
	store, err := service.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	store.LocalMail = true
	app := New(store)
	query := func(kind, token string, status int) []handler.ModelProviderDTO {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/models/providers?model_type="+kind, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != status || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s got %d", kind, rec.Code)
		}
		if status != 200 {
			return nil
		}
		var out struct {
			Success bool
			Data    []handler.ModelProviderDTO
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.Success {
			t.Fatal("invalid provider response", err)
		}
		return out.Data
	}
	query("chat", "", 401)
	ctx := context.Background()
	account := service.Credentials{Email: "catalog@example.invalid", Action: "verify"}
	verification, err := store.Account(ctx, account, "loopback")
	if err != nil {
		t.Fatal(err)
	}
	account.Action, account.Code, account.Password = "register", verification["LocalCode"], "temporary-learning"
	result, err := store.Account(ctx, account, "loopback")
	if err != nil {
		t.Fatal(err)
	}
	token := result["Token"]
	query("invalid", token, 400)
	all := query("", token, 200)
	if len(all) != 30 || len(all) != len(providers.Builtins()) {
		t.Fatalf("incomplete catalog %d", len(all))
	}
	for _, kind := range []string{"chat", "embedding", "rerank"} {
		mt, _ := models.ParseModelType(kind)
		got := query(kind, token, 200)
		want := modelruntime.ListByType(mt)
		if len(got) != len(want) || got[0].Value != "generic" {
			t.Fatalf("wrong group: %s", kind)
		}
		count := 0
		for i, p := range got {
			v := want[i]
			if p.Value != v.ID || p.DefaultURLs[kind] != v.GetDefaultURL(mt) || p.Label != v.Name || p.RequiresAuth != v.RequiresAuth {
				t.Fatal("wrong metadata", p.Value)
			}
			if len(v.Icon) > 0 && !strings.HasPrefix(p.Icon, "data:image/svg+xml;base64,") {
				t.Fatal("missing inline icon", p.Value)
			}
			for _, m := range p.Models {
				if m.Type != kind || m.ID == "" {
					t.Fatalf("wrong model %s/%s for %s", p.Value, m.ID, kind)
				}
				count++
			}
			if v.ID == "aliyun" && p.Labels["zh-CN"] != "阿里云 DashScope" {
				t.Fatal("localization lost")
			}
		}
		if count == 0 {
			t.Fatal("no model suggestions", kind)
		}
		t.Logf("%s: %d providers, %d visible models", kind, len(got), count)
	}
}
