package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"learnmind/internal/models"
	"learnmind/internal/models/api"
	"learnmind/internal/models/pricing"
)

type PriceLookup struct {
	pricing.Target
	AI   bool
	Page string
}

func (s Session) LookupPrice(in PriceLookup) (ModelPrice, error) {
	return s.lookupPrice(in, nil)
}

func (s Session) lookupPrice(in PriceLookup, read pricing.Reader) (ModelPrice, error) {
	var result ModelPrice
	kind, ok := models.ParseModelType(in.Kind)
	if !ok || (in.Kind != "chat" && in.Kind != "embedding" && in.Kind != "rerank") {
		return result, Problem("未知模型用途")
	}
	in.Name = strings.TrimSpace(in.Name)
	in.URL = strings.TrimRight(strings.TrimSpace(in.URL), "/")
	if in.Name == "" || len(in.Name) > 250 || strings.ContainsAny(in.Name, "\r\n") {
		return result, Problem("请先选择模型或填写模型 ID")
	}
	m := Model{Provider: in.Provider, Kind: in.Kind, URL: in.URL}
	vendor, err := m.selectProvider(kind)
	if err != nil {
		return result, err
	}
	in.Provider = m.Provider
	if !in.Matches(vendor.GetDefaultURL(kind)) {
		return result, Problem("自定义地址的价格可能与官方不同，请按实际渠道手动填写")
	}
	// Do not let a family pattern, alias or different task supply another price.
	var spec models.ModelSpec
	for _, entry := range vendor.ModelsByType(kind) {
		if entry.ID == in.Name {
			spec = entry
			break
		}
	}
	if spec.ID == "" {
		for _, entry := range vendor.Models() {
			if entry.ID == in.Name && !entry.Deprecated {
				return result, Problem("该模型与所选用途不符，请核对模型 ID")
			}
		}
	}
	ctx, cancel := context.WithTimeout(s.Context, 60*time.Second)
	defer cancel()
	var extract pricing.Extractor
	if in.AI {
		if pricing.PricePage(in.Provider) == "" {
			return result, Problem("该服务商暂不支持 AI 查价，请使用查询价格或手动填写")
		}
		chat, e := s.model("chat")
		if e != nil {
			return result, Problem("请先启用生成模型，再使用 AI 查价")
		}
		extract = func(ctx context.Context, system, prompt string) (string, error) {
			session := s
			session.Context = ctx
			return session.completeWithOptions(chat, "AI 查价", system, prompt, nil, &api.Options{MaxTokens: 512, Thinking: api.Ptr(false)})
		}
	}
	quote, err := pricing.LookupWithPage(ctx, in.Target, spec, read, extract, strings.TrimSpace(in.Page))
	if err != nil {
		var p Problem
		if errors.As(err, &p) {
			return result, p
		}
		for _, known := range []error{pricing.ErrUnavailable, pricing.ErrNetwork, pricing.ErrExchange, pricing.ErrEvidence, pricing.ErrPage} {
			if errors.Is(err, known) {
				return result, Problem(known.Error())
			}
		}
		return result, Problem("价格查询未完成，请稍后重试")
	}
	result = ModelPrice{Record: s.NewRecord(), Target: in.Target, Quote: quote}
	// Never hold the account lock during a public download or model request.
	defer s.Lock()()
	err = s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		var profile Profile
		if tx.Where("owner=?", s.User).First(&profile).Error != nil {
			return Expired
		}
		if e := tx.Where("owner=? AND saved=? AND created_at<?", s.User, false, time.Now().Add(-time.Hour)).Delete(&ModelPrice{}).Error; e != nil {
			return e
		}
		return tx.Create(&result).Error
	})
	return result, err
}

func (m Model) priceTarget() pricing.Target {
	return pricing.Target{Provider: m.providerID(), Kind: m.Kind, URL: m.URL, Name: m.Name}
}

// Bind quotes to their issuing account and exact route. Nothing except the
// server-side price ID is trusted when applying a public quote.
func (s Session) attachPrice(m *Model, allowDraft bool) error {
	if m.PriceID == "" {
		return nil
	}
	var record ModelPrice
	if err := s.Load(m.PriceID, &record); err != nil || record.Target != m.priceTarget() ||
		(!record.Saved && (!allowDraft || time.Since(record.CreatedAt) > time.Hour)) {
		return Problem("报价已失效或与当前模型不匹配，请重新查询")
	}
	r := record.Quote.CNY
	m.Price, m.InputPrice, m.CachedInputPrice, m.OutputPrice = 0, r.Input, r.Cached, r.Output
	m.quote = &record.Quote
	return nil
}

func (s Session) saveModel(m *Model) error {
	return s.DB.WithContext(s.Context).Transaction(func(tx *gorm.DB) error {
		if m.PriceID != "" {
			current := tx.Model(&ModelPrice{}).Where("owner=? AND id=?", s.User, m.PriceID).Update("saved", true)
			if current.Error != nil {
				return current.Error
			}
			if current.RowsAffected != 1 {
				return Problem("请重新查询价格")
			}
			if err := tx.Where("owner=? AND saved=? AND kind=? AND provider=? AND url=? AND name=? AND id<>?", s.User, true, m.Kind, m.Provider, m.URL, m.Name, m.PriceID).Delete(&ModelPrice{}).Error; err != nil {
				return err
			}
		}
		return tx.Save(m).Error
	})
}
