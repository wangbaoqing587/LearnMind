package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"learnmind/internal/models/api"
)

// Return identical vectors for different models, so mixing two equal-width
// vector spaces would surface as a false semantic match.
func recordEmbeddingInputs(t *testing.T) func() []string {
	t.Helper()
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	client := api.HTTPClient
	t.Cleanup(func() { api.HTTPClient = client })
	var mu sync.Mutex
	var inputs []string
	api.HTTPClient = &http.Client{Transport: modelTransport(func(r *http.Request) (*http.Response, error) {
		var body struct{ Input []string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		if r.URL.Path != "/v1/embeddings" || len(body.Input) == 0 {
			t.Errorf("unexpected embedding request at %s", r.URL.Path)
		}
		mu.Lock()
		inputs = append(inputs, body.Input...)
		mu.Unlock()
		rows := make([]map[string]any, len(body.Input))
		for i := range rows {
			rows[i] = map[string]any{"index": i, "embedding": []float32{1, 0, 0, 0}}
		}
		b, err := json.Marshal(map[string]any{"data": rows})
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})}
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		got := inputs
		inputs = nil
		return got
	}
}

func embeddingRequest(name string) ModelRequest {
	return ModelRequest{Model: Model{Kind: "embedding", Name: name, URL: "http://127.0.0.1:18096/v1"}, Action: "enable", Key: "synthetic"}
}

func TestEmbeddingFollowsDocumentIngestion(t *testing.T) {
	takeInputs := recordEmbeddingInputs(t)
	s, _ := register(t, newTestStore(t), "index@example.invalid")
	old, lib := data(t, s)
	expect(t, old.EmbeddingModelKey == "" && len(takeInputs()) == 0, "unexpected initial vector")
	before, err := s.Passages(old.ID, 1, 0)
	success(t, err)
	modelA := embeddingRequest("model-a")
	probe := modelA
	probe.Action = "test"
	success(t, s.Configure(probe))
	success(t, s.Configure(modelA))
	expect(t, slices.Equal(takeInputs(), []string{"hello", "hello"}), "settings should only probe")
	hits, err := s.Search(Inquiry{Text: "条件概率", DocumentID: old.ID})
	success(t, err)
	expect(t, len(hits) > 0 && len(takeInputs()) == 0, "keyword-only document should not call a model")

	upload := func(name, text string) Document {
		t.Helper()
		d, err := s.Import(lib.ID, name, "", []byte(text), "")
		success(t, err)
		d = ready(t, s, d)
		expect(t, d.Status == "ready" && d.EmbeddingModelKey != "", d.Problem)
		expect(t, slices.Equal(takeInputs(), strings.Split(text, "\n")), "expected only the new document's chunks")
		return d
	}
	a := upload("a.txt", "first lesson\napple")
	pa, err := s.Passages(a.ID, 1, 0)
	success(t, err)
	rekey := modelA
	rekey.Key, rekey.Price = "rotated", 34
	success(t, s.Configure(rekey))
	findOnly := func(want Document) {
		t.Helper()
		results, err := s.Search(Inquiry{Text: "unrelated", LibraryID: lib.ID})
		success(t, err)
		expect(t, len(results) == want.Count, "unexpected semantic matches", results)
		for _, r := range results {
			expect(t, r.DocumentID == want.ID, "used an incompatible vector", r)
		}
	}
	findOnly(a)
	expect(t, slices.Equal(takeInputs(), []string{"hello", "unrelated"}), "rotation changed the vector space")
	success(t, s.Configure(embeddingRequest("model-b")))
	hits, err = s.Search(Inquiry{Text: "apple", DocumentID: a.ID})
	success(t, err)
	expect(t, len(hits) == 1 && hits[0].DocumentID == a.ID, "lost old full text index")
	expect(t, slices.Equal(takeInputs(), []string{"hello"}), "changed model processed previously indexed text")
	b := upload("b.txt", "second lesson\nbanana")
	expect(t, a.EmbeddingModelKey != b.EmbeddingModelKey, "reused row identity")
	findOnly(b)
	success(t, s.Configure(ModelRequest{Model: Model{Kind: "embedding"}, Action: "disable"}))
	hits, err = s.Search(Inquiry{Text: "unrelated"})
	success(t, err)
	expect(t, len(hits) == 0, "inactive model used")
	success(t, s.Configure(ModelRequest{Model: Model{Kind: "embedding"}, Action: "delete"}))
	success(t, s.Configure(modelA))
	findOnly(a)
	expect(t, slices.Equal(takeInputs(), []string{"unrelated", "hello", "unrelated"}), "unexpected extra model calls")
	for _, check := range []struct {
		doc      Document
		passages []Passage
	}{{old, before}, {a, pa}} {
		var current Document
		success(t, s.Load(check.doc.ID, &current))
		expect(t, current.Status == "ready" && current.UpdatedAt.Equal(check.doc.UpdatedAt) && current.EmbeddingModelKey == check.doc.EmbeddingModelKey, "model settings touched document")
		after, err := s.Passages(current.ID, 1, 0)
		success(t, err)
		for i, p := range check.passages {
			expect(t, len(after) == len(check.passages) && after[i].ID == p.ID, "model settings replaced passages")
		}
	}
}

func TestLegacyIndexUpgradeDoesNotReembed(t *testing.T) {
	takeInputs := recordEmbeddingInputs(t)
	dir := t.TempDir()
	store, err := Open(dir)
	success(t, err)
	store.LocalMail = true
	s, token := register(t, store, "legacy-index@example.invalid")
	plain, lib := data(t, s)
	success(t, s.Configure(embeddingRequest("model-a")))
	v, err := s.Import(lib.ID, "indexed.txt", "", []byte("previously indexed"), "")
	success(t, err)
	v = ready(t, s, v)
	expect(t, v.EmbeddingModelKey != "", v.Problem)
	takeInputs()
	// Simulate the schema of a pre-upgrade installation in the temporary store.
	success(t, store.DB.Exec("ALTER TABLE documents DROP COLUMN embedding_model_key").Error)
	store.Close()

	reopened, err := Open(dir)
	success(t, err)
	defer reopened.Close()
	s, err = reopened.Authenticate(context.Background(), token)
	success(t, err)
	var migrated, keywords Document
	success(t, s.Load(v.ID, &migrated))
	success(t, s.Load(plain.ID, &keywords))
	expect(t, migrated.EmbeddingModelKey == v.EmbeddingModelKey && migrated.UpdatedAt.Equal(v.UpdatedAt) && keywords.EmbeddingModelKey == "", "incorrect legacy model attribution")
	expect(t, len(takeInputs()) == 0, "migration called provider")
	hits, err := s.Search(Inquiry{Text: "unrelated"})
	success(t, err)
	expect(t, len(hits) == 1 && hits[0].DocumentID == v.ID, "lost old vector")
	success(t, s.Configure(embeddingRequest("model-b")))
	success(t, migrateDocumentEmbeddingKeys(s.DB))
	var unchanged Document
	success(t, s.Load(v.ID, &unchanged))
	expect(t, unchanged.EmbeddingModelKey == v.EmbeddingModelKey, "existing vector was rebound")
}
