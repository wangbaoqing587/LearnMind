// Adapted from the upstream project internal/modelgov/event.go, Price.cost (MIT).
// See licenses/ThirdPartyNotices.txt.
package service

import (
	"math"
	"time"
)

func (m Model) validPrices() bool {
	for _, price := range []*float64{&m.Price, m.InputPrice, m.CachedInputPrice, m.OutputPrice} {
		if price != nil && (*price < 0 || *price > 100000 || math.IsNaN(*price)) {
			return false
		}
	}
	return true
}

// Missing cache prices inherit the standard input rate. A configured zero
// means free. Older clients and databases supply only Price.
func (m Model) prices() (input, cached, output *float64) {
	input, cached, output = m.InputPrice, m.CachedInputPrice, m.OutputPrice
	if input == nil && cached == nil && output == nil && m.Price > 0 {
		input, output = &m.Price, &m.Price
	}
	if m.Kind == "embedding" || m.Kind == "rerank" {
		return input, input, input
	}
	if cached == nil {
		cached = input
	}
	return
}

func (u *Usage) applyPrices(m Model) { u.applyPricesAt(m, time.Now()) }
func (u *Usage) applyPricesAt(m Model, start time.Time) {
	u.Cost, u.UsageCosts = 0, UsageCosts{}
	charge := func(n int, price *float64) *float64 {
		if n <= 0 {
			return nil
		}
		if price == nil {
			u.UnpricedTokens += int64(n)
			return nil
		}
		value := float64(n) * (*price) / 1e6
		u.Cost += value
		return &value
	}
	count := func(n *int) int {
		if n == nil {
			return 0
		}
		return max(0, *n)
	}
	in, out := count(u.InputTokens), count(u.OutputTokens)
	if m.quote != nil {
		r := m.quote.At(start, in)
		m.InputPrice, m.CachedInputPrice, m.OutputPrice = r.Input, r.Cached, r.Output
	}
	input, cached, output := m.prices()
	hit := min(in, count(u.CacheRead))
	// Cache writes are standard input. Neither reads nor writes are additional
	// tokens. Round only at display time, including for sub-micro-yuan charges.
	u.InputCost = charge(in-hit, input)
	u.CachedInputCost = charge(hit, cached)
	u.OutputCost = charge(out, output)
	// When a provider only reports a total, use the conservative rate.
	// Missing input/output rates cannot establish that estimate.
	var other *float64
	if input != nil && output != nil {
		price := max(*input, *output)
		other = &price
	}
	u.OtherCost = charge(u.Tokens-in-out, other)
}
