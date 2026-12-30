package pricing

import (
	"context"
	"encoding/json"
	"strconv"

	"learnmind/internal/models/api"
)

func openRouter(ctx context.Context, t Target, read Reader) (Quote, error) {
	source := routerURL
	if t.Kind == "embedding" {
		source = embeddingURL
	}
	raw, err := read(ctx, source)
	if err != nil {
		return Quote{}, err
	}
	var list struct {
		Data []struct {
			ID      string
			Pricing map[string]json.RawMessage
		}
	}
	if json.Unmarshal(raw, &list) != nil {
		return Quote{}, ErrNetwork
	}
	for _, m := range list.Data {
		if m.ID != t.Name {
			continue
		}
		// OpenRouter publishes dollars per token, including explicit free tiers.
		parse := func(key string) *float64 {
			raw, ok := m.Pricing[key]
			if !ok {
				return nil
			}
			var n json.Number
			if json.Unmarshal(raw, &n) != nil {
				return nil
			}
			value, err := strconv.ParseFloat(n.String(), 64)
			if err != nil || value < 0 {
				return nil
			}
			return api.Ptr(value)
		}
		rates := Rates{Input: parse("prompt")}
		if t.Kind == "chat" {
			rates.Cached, rates.Output = parse("input_cache_read"), parse("completion")
			if m.Pricing["input_cache_read"] != nil && rates.Cached == nil {
				return Quote{}, ErrUnavailable
			}
		}
		if m.Pricing["request"] != nil {
			fee := parse("request")
			if fee == nil || *fee != 0 {
				return Quote{}, ErrUnavailable
			}
		}
		return Quote{Source: "official", SourceURL: source, Currency: "USD", Original: rates.scale(1e6)}, nil
	}
	return Quote{}, ErrUnavailable
}

func directory(ctx context.Context, t Target, read Reader) (Quote, error) {
	id := directories[t.Provider]
	if t.Provider == "moonshot" && t.URL == "https://api.moonshot.cn/v1" {
		id = "moonshotai-cn"
	}
	if id == "" {
		return Quote{}, ErrUnavailable
	}
	raw, err := read(ctx, directoryURL)
	if err != nil {
		return Quote{}, err
	}
	// Decode just the selected channel. The full index has several thousand models.
	var data map[string]json.RawMessage
	if json.Unmarshal(raw, &data) != nil {
		return Quote{}, ErrNetwork
	}
	var provider struct{ Models map[string]json.RawMessage }
	if json.Unmarshal(data[id], &provider) != nil {
		return Quote{}, ErrUnavailable
	}
	var item struct {
		ID, Type string
		Cost     struct {
			Rates
			Currency string
			Tiers    []struct {
				Rates
				Tier struct {
					Type string
					Size int
				}
			}
			Long *Rates `json:"context_over_200k"`
		}
	}
	if json.Unmarshal(provider.Models[t.Name], &item) != nil || item.ID != t.Name {
		return Quote{}, ErrUnavailable
	}
	if item.Type == "" {
		item.Type = "chat"
	}
	c := item.Cost
	if item.Type != t.Kind || (c.Currency != "" && c.Currency != "USD") || !c.Rates.valid(t.Kind) {
		return Quote{}, ErrUnavailable
	}
	if t.Kind != "chat" {
		c.Output, c.Cached = nil, nil
	}
	// An all-zero third-party entry is often a placeholder for an unknown price.
	if *c.Input == 0 && (c.Output == nil || *c.Output == 0) {
		return Quote{}, ErrUnavailable
	}
	q := Quote{Source: "directory", SourceURL: directoryURL, Currency: "USD", Original: c.Rates}
	previous := 0
	for _, v := range c.Tiers {
		if v.Tier.Type != "context" || v.Tier.Size <= previous || !v.Rates.valid(t.Kind) {
			return Quote{}, ErrUnavailable
		}
		previous = v.Tier.Size
		q.Tiers = append(q.Tiers, Tier{Above: previous, Rates: v.Rates})
	}
	if len(q.Tiers) == 0 && c.Long != nil {
		q.Tiers = []Tier{{Above: 200000, Rates: *c.Long}}
	}
	return q, nil
}
