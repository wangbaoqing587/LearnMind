// Adapted from the upstream project internal/modelgov/report.go (MIT).
// See licenses/ThirdPartyNotices.txt. Reports belong to the signed-in learner.
package service

import (
	"time"

	"gorm.io/gorm"
)

type UsageFilter struct {
	Days         int
	Model, Group string
}

type UsageTotals struct {
	UsageCosts
	Key                                                 string
	Calls, Failed, Estimated, Unknown, Unpriced, Tokens int64
	InputTokens, OutputTokens, CacheRead, CacheWrite    *int64
	Cost                                                float64
}

type UsageReport struct {
	From, Through string
	Models        []string
	Daily, Groups []UsageTotals
	Recent        []Usage
}

// A zero price doesn't establish that the provider charged nothing. Never
// reprice past requests with the current model settings.
const usageAggregates = `,
    COUNT(*) AS calls,
    SUM(CASE WHEN status <> 'ok' THEN 1 ELSE 0 END) AS failed,
    SUM(CASE WHEN quality='estimated' THEN 1 ELSE 0 END) AS estimated,
    SUM(CASE WHEN COALESCE(quality, '') IN ('','unknown') THEN 1 ELSE 0 END) AS unknown,
    SUM(CASE WHEN unpriced_tokens > 0 OR (tokens>0 AND cost=0 AND input_cost IS NULL AND cached_input_cost IS NULL AND output_cost IS NULL AND other_cost IS NULL)
        THEN 1 ELSE 0 END) AS unpriced,
    SUM(COALESCE(unpriced_tokens, CASE WHEN cost=0 THEN tokens ELSE 0 END)) AS unpriced_tokens,
    SUM(input_cost) AS input_cost, SUM(cached_input_cost) AS cached_input_cost,
    SUM(output_cost) AS output_cost,
    SUM(CASE WHEN cost>0 AND input_cost IS NULL AND cached_input_cost IS NULL AND output_cost IS NULL AND other_cost IS NULL THEN cost ELSE other_cost END) AS other_cost,
    SUM(input_tokens) AS input_tokens, SUM(output_tokens) AS output_tokens,
    SUM(cache_read) AS cache_read, SUM(cache_write) AS cache_write,
    SUM(tokens) AS tokens, SUM(cost) AS cost`

func summarizeUsage(q *gorm.DB, column string) ([]UsageTotals, error) {
	rows := []UsageTotals{}
	err := q.Select(column + " AS key" + usageAggregates).Group(column).
		Order("calls DESC, key").Scan(&rows).Error
	return rows, err
}

func (s Session) ModelUsage(f UsageFilter) (UsageReport, error) {
	return s.usageAt(f, time.Now())
}

func (s Session) usageAt(f UsageFilter, now time.Time) (UsageReport, error) {
	var r UsageReport
	if f.Days == 0 {
		f.Days = 30
	}
	if f.Group == "" {
		f.Group = "model"
	}
	if (f.Days != 7 && f.Days != 30 && f.Days != 90) || (f.Group != "model" && f.Group != "purpose") {
		return r, Problem("无效的用量统计范围或分组")
	}
	day := func(offset int) string { return now.UTC().AddDate(0, 0, offset).Format(time.DateOnly) }
	r.From, r.Through = day(1-f.Days), day(0)
	// All three views use one SQLite snapshot. Daily includes the preceding
	// period only for comparison. Details and groups include this period only.
	err := s.Scope().Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&Usage{}).Session(&gorm.Session{})
		if err := q.Distinct("model").Order("model").Pluck("model", &r.Models).Error; err != nil {
			return err
		}
		if f.Model != "" {
			q = q.Where("model = ?", f.Model)
		}
		q = q.Where("date(created_at) <= ?", r.Through).Session(&gorm.Session{})
		var err error
		r.Daily, err = summarizeUsage(q.Where("date(created_at) >= ?", day(1-2*f.Days)), "date(created_at)")
		if err != nil {
			return err
		}
		current := q.Where("date(created_at) >= ?", r.From).Session(&gorm.Session{})
		r.Groups, err = summarizeUsage(current, f.Group)
		if err != nil {
			return err
		}
		return current.Order("julianday(created_at) DESC, rowid DESC").Limit(100).Find(&r.Recent).Error
	})
	return r, err
}
