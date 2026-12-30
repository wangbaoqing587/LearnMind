package pricing

import (
	"regexp"
	"strconv"
	"strings"
)

type candidate struct {
	Header, Row  []string
	Region       string `json:",omitempty"`
	ModelTitle   string `json:",omitempty"`
	OriginalRows string `json:",omitempty"`
}

var (
	regionHeader   = regexp.MustCompile(`(?i)^(?:华北\s*2[（(]北京[）)]|北京|中国内地|中国大陆|新加坡|国际|海外|全球|中国香港|美国.*|日本.*|欧洲.*|亚太.*|华东.*|华南.*|.*（首尔）|Singapore|Beijing)$`)
	mainland       = regexp.MustCompile(`(?i)^(?:华北\s*2[（(]北京[）)]|北京|中国内地|中国大陆|Beijing)$`)
	international  = regexp.MustCompile(`(?i)^(?:国际|海外|全球|新加坡|Singapore|International|Global)$`)
	amountPattern  = regexp.MustCompile(`(?i)^(?:文本输入\s*[:：]\s*)?(?:¥|￥|\$|USD|CNY|RMB)?\s*([0-9]+(?:\.[0-9]+)?)\s*(?:元|美元|USD|CNY)?$`)
	millionPattern = regexp.MustCompile(`(?i)(?:百万|1,000,000|1\s*M|/\s*M)\s*(?:tokens?|tok)`)
	priceHeader    = regexp.MustCompile(`(?i)输入|input|单价|价格|price`)
	inputHeader    = regexp.MustCompile(`(?i)输入|input|prompt|^单价|^价格|^price`)
	outputHeader   = regexp.MustCompile(`(?i)输出|output|completion`)
	cacheHeader    = regexp.MustCompile(`(?i)缓存命中|缓存读取|cache[ _-]*(?:hit|read)|cached input`)
	excludedHeader = regexp.MustCompile(`(?i)缓存存储|cache[ _-]*(?:storage|write)|图片|音频|audio|image|批量|batch|/小时|/次|免费额度`)
	textItem       = regexp.MustCompile(`(?i)^(?:文本输入|输入|text input|input)$`)
)

func (c candidate) evidence() string {
	var lines []string
	if c.ModelTitle != "" {
		lines = append(lines, c.ModelTitle)
	}
	if c.Region != "" {
		lines = append(lines, c.Region)
	}
	if c.OriginalRows != "" {
		return strings.Join(append(lines, c.OriginalRows), "\n")
	}
	return strings.Join(append(lines, strings.Join(c.Header, " | "), strings.Join(c.Row, " | ")), "\n")
}

func (c candidate) value(index int, expected *regexp.Regexp) *float64 {
	if index < 1 || index > len(c.Row) {
		return nil
	}
	heading := c.Header[index-1]
	if !expected.MatchString(heading) || excludedHeader.MatchString(heading) ||
		(expected == inputHeader && cacheHeader.MatchString(heading)) {
		return nil
	}
	match := amountPattern.FindStringSubmatch(c.Row[index-1])
	if match == nil {
		return nil
	}
	n, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return nil
	}
	return &n
}

func (c candidate) currency() string {
	evidence := c.evidence()
	usd := strings.Contains(evidence, "$") || strings.Contains(evidence, "USD") || strings.Contains(evidence, "美元")
	cny := strings.ContainsAny(strings.ReplaceAll(evidence, "美元", ""), "元¥￥") || strings.Contains(evidence, "CNY")
	if cny == usd {
		return ""
	}
	if cny {
		return "CNY"
	}
	return "USD"
}

// A summary identifies the model in a row. A detail page may identify it
// only in the heading and put the billing unit in its own column.
func (d document) prices(t Target) []candidate {
	match := regexp.MustCompile(`(?i)(?:^|[^a-z0-9._/-])` + regexp.QuoteMeta(t.Name) + `(?:$|[^a-z0-9._/-])`)
	isDetail := strings.EqualFold(d.title, t.Name)
	mimoUnits := t.Provider == "mimo" && millionPattern.MatchString(strings.Join(d.lines, " "))
	var found []candidate
	size := 0
	for _, table := range d.tables {
		if t.Provider == "aliyun" && table.region != "" && !mainland.MatchString(table.region) {
			continue
		}
		if isDetail && t.Kind == "chat" {
			if choice, ok := table.chatPrice(d.title); ok {
				if len(found) >= 8 || size+len(choice.evidence()) > 12000 {
					return found
				}
				size += len(choice.evidence())
				found = append(found, choice)
				continue
			}
		}
		var header []string
		for _, cells := range table.rows {
			if len(cells) < 2 {
				continue
			}
			line := strings.Join(cells, " | ")
			named := match.MatchString(cells[0]) || match.MatchString(cells[1])
			item := isDetail && t.Kind != "chat" && textItem.MatchString(cells[0])
			if !named && !item {
				if header == nil && priceHeader.MatchString(line) && len(line) < 1400 {
					header = cells
				}
				continue
			}
			if len(header) != len(cells) || len(line) > 1000 {
				continue
			}
			c := candidate{Header: header, Row: cells, Region: table.region}
			if item {
				c.ModelTitle = d.title
			}
			units := millionPattern.MatchString(strings.Join(header, " ")) || mimoUnits
			skip := false
			for i, h := range header {
				if h == "单位" || strings.EqualFold(h, "unit") {
					units = millionPattern.MatchString(cells[i])
				}
				if t.Provider == "aliyun" && international.MatchString(cells[i]) {
					skip = true
				}
			}
			if skip || !units || c.currency() == "" {
				continue
			}
			input, output := false, false
			for i := range header {
				input = input || c.value(i+1, inputHeader) != nil
				output = output || c.value(i+1, outputHeader) != nil
			}
			if !input || (t.Kind == "chat") != output {
				continue
			}
			size += len(c.evidence())
			if size > 12000 || len(found) >= 8 {
				return found
			}
			found = append(found, c)
		}
	}
	return found
}

// Only unambiguous input-only CNY rows qualify for lookup without AI.
func inputPrice(source string, choices []candidate) (Quote, bool) {
	if len(choices) != 1 || choices[0].currency() != "CNY" {
		return Quote{}, false
	}
	c := choices[0]
	var input *float64
	for i := range c.Header {
		if value := c.value(i+1, inputHeader); value != nil {
			if input != nil {
				return Quote{}, false
			}
			input = value
		}
	}
	if input == nil {
		return Quote{}, false
	}
	return Quote{Source: "official", SourceURL: source, Evidence: c.evidence(), Currency: "CNY", Original: Rates{Input: input}}, true
}

// Transpose a per-model table for the cell selector, retaining the exact
// price rows for evidence. Do not combine tiers, modalities or regions.
func (table priceTable) chatPrice(model string) (candidate, bool) {
	var empty candidate
	if len(table.rows) < 3 {
		return empty, false
	}
	header := table.rows[0]
	if len(header) != 3 || header[0] != "计费项" || !strings.HasPrefix(header[1], "价格") || header[2] != "单位" {
		return empty, false
	}
	c := candidate{Region: table.region, ModelTitle: model, OriginalRows: strings.Join(header, " | ")}
	seen := map[string]bool{}
	for _, row := range table.rows[1:] {
		if len(row) != 3 {
			return empty, false
		}
		key := ""
		switch row[0] {
		case "输入", "文本输入", "输入（缓存未命中）":
			key = "input"
		case "输出", "文本输出":
			key = "output"
		case "输入（缓存命中）", "缓存命中":
			key = "cache"
		default:
			continue
		}
		if seen[key] || !millionPattern.MatchString(row[2]) || !amountPattern.MatchString(row[1]) {
			return empty, false
		}
		seen[key] = true
		c.Header = append(c.Header, row[0])
		c.Row = append(c.Row, row[1])
		c.OriginalRows += "\n" + strings.Join(row, " | ")
	}
	return c, seen["input"] && seen["output"] && c.currency() != ""
}
