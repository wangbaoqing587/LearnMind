package pricing

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Read both published rows. Never extrapolate peak charges from a stale
// built-in discount or silently apply the off-peak price all day.
func deepSeek(ctx context.Context, name string, read Reader) (Quote, error) {
	raw, err := read(ctx, deepSeekURL)
	if err != nil {
		return Quote{}, err
	}
	lines := parseDocument(raw).lines
	text := strings.Join(strings.Fields(strings.Join(lines, "")), "")
	if !strings.Contains(text, "北京时间周一至周五（不含中国法定节假日）9:00-12:00、14:00-18:00为高峰时段") {
		return Quote{}, ErrEvidence
	}
	col, count := -1, 0
	field := ""
	var low, high Rates
	for _, line := range lines {
		row := strings.Split(line, " | ")
		if len(row) < 2 {
			continue
		}
		if row[0] == "模型" {
			count = len(row) - 1
			col = slices.Index(row[1:], name)
			continue
		}
		if col < 0 || len(row) <= count {
			continue
		}
		labels := row[:len(row)-count]
		slot := labels[len(labels)-1]
		if slot != "空闲时段" && slot != "高峰时段" {
			continue
		}
		if len(labels) > 1 {
			field = strings.ToLower(strings.ReplaceAll(labels[len(labels)-2], " ", ""))
		}
		cell := row[len(labels)+col]
		amount, e := strconv.ParseFloat(strings.TrimSuffix(cell, "元"), 64)
		if !strings.HasSuffix(cell, "元") || e != nil || amount <= 0 {
			return Quote{}, ErrEvidence
		}
		r := &low
		if slot == "高峰时段" {
			r = &high
		}
		switch field {
		case "百万tokens输入（缓存命中）":
			r.Cached = &amount
		case "百万tokens输入（缓存未命中）":
			r.Input = &amount
		case "百万tokens输出":
			r.Output = &amount
		default:
			return Quote{}, ErrEvidence
		}
		if high.Output != nil && low.Output != nil {
			break
		}
	}
	if col < 0 {
		return Quote{}, ErrUnavailable
	}
	if low.Cached == nil || high.Cached == nil || !low.valid("chat") || !high.valid("chat") {
		return Quote{}, ErrEvidence
	}
	return Quote{Source: "official", SourceURL: deepSeekURL, Currency: "CNY", Original: low, Peak: &high}, nil
}

var beijing = time.FixedZone("CST", 8*3600)

func deepSeekPeak(start time.Time) bool {
	t := start.In(beijing)
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return false
	}
	if h := t.Hour(); !(h >= 9 && h < 12 || h >= 14 && h < 18) {
		return false
	}
	// Statutory holidays (全国年节及纪念日放假办法, effective 2025).
	// Weekends are always off-peak, even when designated as work days.
	md := int(t.Month())*100 + t.Day()
	switch md {
	case 101, 501, 502, 1001, 1002, 1003:
		return false
	}
	// Lunar New Year's Eve through day three, Qingming, Duanwu and Mid-Autumn.
	dates := map[int][]int{
		2026: {216, 217, 218, 219, 405, 619, 925},
		2027: {205, 206, 207, 208, 405, 609, 915},
		2028: {125, 126, 127, 128, 404, 528, 1003},
		2029: {212, 213, 214, 215, 404, 616, 922},
		2030: {202, 203, 204, 205, 405, 605, 912},
	}
	return !slices.Contains(dates[t.Year()], md)
}
