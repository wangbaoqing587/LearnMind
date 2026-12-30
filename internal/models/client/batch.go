// Adapted from the upstream project internal/models/{embedding,rerank}/protocol.go
// (MIT). See licenses/ThirdPartyNotices.txt.
package client

import (
	"context"
	"fmt"
	"golang.org/x/sync/errgroup"
	"learnmind/internal/models/api"
	"math"
	"sort"
	"unicode/utf8"
)

type protocolEmbedder struct {
	inner     api.Embedder
	settings  api.EmbeddingsSettings
	modelName string
}

func (e *protocolEmbedder) Embed(ctx context.Context, texts []string, kind api.EmbedInputType) ([][]float32, error) {
	batches, err := api.SplitBatches(texts, 0, e.settings.BatchLimits())
	if err != nil {
		return nil, fmt.Errorf("%s embedding: %w", e.modelName, err)
	}
	out := make([][]float32, len(texts))
	// Serial on purpose. BatchEmbedWithPool and the per-model concurrency
	// gate already bound how many requests are in flight; fanning out again
	// here would multiply past both, and a one-text-per-request vendor would
	// turn every pool chunk into a burst.
	for _, batch := range batches {
		vectors, err := api.RunBatch(ctx, "", batch.Items, 0, func(sub context.Context) ([][]float32, error) {
			return e.inner.Embed(sub, batch.Items, kind)
		})
		if err != nil {
			return nil, err
		}
		if len(vectors) != len(batch.Items) {
			return nil, fmt.Errorf(
				"%s embedding: %d vectors for %d inputs", e.modelName, len(vectors), len(batch.Items),
			)
		}
		copy(out[batch.Start:], vectors)
	}
	return out, nil
}

type protocolReranker struct {
	inner     api.Reranker
	settings  api.RerankSettings
	modelName string
}

const defaultBatchConcurrency = 4

func (r *protocolReranker) Rerank(
	ctx context.Context, query string, documents []string,
) ([]api.RerankResult, error) {
	if len(documents) == 0 {
		return nil, nil
	}

	// The query travels in every request, so an over-long one cannot be made
	// to fit by splitting the documents. SplitBatches charges it to each
	// batch but only against a whole-request budget; a vendor that caps the
	// query on its own is checked here.
	if limit := r.settings.MaxQueryChars; limit > 0 {
		if length := utf8.RuneCountInString(query); length > limit {
			return nil, fmt.Errorf(
				"%s rerank: query is %d characters; the limit is %d",
				r.modelName, length, limit,
			)
		}
	}

	batches, err := api.SplitBatches(documents, utf8.RuneCountInString(query), r.settings.BatchLimits())
	if err != nil {
		return nil, fmt.Errorf("%s rerank: %w", r.modelName, err)
	}

	// Each batch is scored against the same query independently, so the
	// per-batch results are comparable and are merged and re-ranked below.
	scored := make([][]api.RerankResult, len(batches))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(r.concurrency())
	for i, batch := range batches {
		group.Go(func() error {
			out, err := api.RunBatch(groupCtx, query, batch.Items, 0,
				func(sub context.Context) ([]api.RerankResult, error) {
					return r.inner.Rerank(sub, query, batch.Items)
				})
			if err != nil {
				return err
			}
			for j := range out {
				if out[j].Index < 0 || out[j].Index >= len(batch.Items) {
					return fmt.Errorf("unexpected rank index %d", out[j].Index)
				}
				out[j].Index += batch.Start
			}
			scored[i] = out
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	results := make([]api.RerankResult, 0, len(documents))
	for _, batch := range scored {
		for _, item := range batch {
			if item.Index < 0 || item.Index >= len(documents) {
				return nil, fmt.Errorf(
					"%s rerank: index %d out of range for %d documents",
					r.modelName, item.Index, len(documents),
				)
			}
			text := item.Text
			if text == "" {
				text = documents[item.Index]
			}
			results = append(results, api.RerankResult{
				Index: item.Index,
				Text:  text,
				Score: normalizeScore(item.Score, r.settings.ScoreScale),
			})
		}
	}
	// A single request comes back ranked, and the retrieval pipeline reads
	// the slice as ranked: it takes results[0] as the best candidate for its
	// threshold fallback. Concatenating per-batch results would make that the
	// best of the first batch only, so the merged set is ordered once here.
	// Ties keep the lower index, which keeps the order stable.
	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	return results, nil
}

func (r *protocolReranker) concurrency() int {
	if r.settings.MaxConcurrency > 0 {
		return r.settings.MaxConcurrency
	}
	return defaultBatchConcurrency
}

// normalizeScore puts every vendor's score on the 0..1 scale the retrieval
// pipeline compares against RerankThreshold.
//
// Most protocols already return a relevance probability. NIM returns the raw
// logit of its relevance head instead — unbounded and routinely negative —
// so a threshold tuned for probabilities would reject almost everything on
// that vendor. The logistic function is the inverse of a log-odds, so this is
// a unit conversion rather than a heuristic: it maps the vendor's own ranking
// onto the scale the rest of the system already speaks, order preserved.
func normalizeScore(score float64, scale api.ScoreScale) float64 {
	if scale != api.ScoreLogit {
		return score
	}
	// Two branches so neither exponential overflows: this is the form the
	// pre-catalog NVIDIA client used, kept verbatim.
	if score >= 0 {
		return 1 / (1 + math.Exp(-score))
	}
	exp := math.Exp(score)
	return exp / (1 + exp)
}
