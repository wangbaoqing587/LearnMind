package pricing

import (
	"context"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"learnmind/internal/models"
)

// Only published documentation paths are eligible. No redirects, user
// credentials, arbitrary hosts or URLs returned by a model are followed.
var docPaths = map[string][]string{
	"aliyun":     {"/zh/model-studio/"},
	"zhipu":      {"/cn/guide/", "/api-reference/"},
	"mimo":       {"/static/docs/", "/docs/"},
	"volcengine": {"/docs/"},
	"minimax":    {"/docs/"},
	"openai":     {"/api/docs/"},
	"anthropic":  {"/docs/"},
	"gemini":     {"/gemini-api/docs/"},
}

func officialURL(provider, source string) string {
	base, err := url.Parse(PricePage(provider))
	if err != nil || base.Host == "" || len(source) > 2048 {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(source))
	if err != nil || u.Scheme != "https" || u.Host != base.Host || u.User != nil || u.RawQuery != "" || u.ForceQuery ||
		strings.ContainsAny(u.Path, "\\%?#\r\n\x00") || path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") {
		return ""
	}
	for _, prefix := range docPaths[provider] {
		if strings.HasPrefix(u.Path, prefix) {
			u.Fragment = ""
			return u.String()
		}
	}
	return ""
}

var catalogSlug = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,119}$`)

func modelPage(t Target, spec models.ModelSpec) string {
	if spec.ID != t.Name || !catalogSlug.MatchString(spec.ID) {
		return ""
	}
	switch t.Provider {
	case "aliyun":
		return "https://help.aliyun.com/zh/model-studio/" + strings.ReplaceAll(spec.ID, ".", "-")
	case "openai":
		return "https://developers.openai.com/api/docs/models/" + spec.ID
	}
	return ""
}

// Some entries cite the original
// publisher, so check the channel again even for bundled sources.
func findPrice(ctx context.Context, t Target, spec models.ModelSpec, read Reader, extract Extractor, page string) (Quote, error) {
	var queue []string
	add := func(raw string) {
		if source := officialURL(t.Provider, raw); source != "" && !slices.Contains(queue, source) && len(queue) < 4 {
			queue = append(queue, source)
		}
	}
	if page != "" {
		add(page)
		if len(queue) == 0 {
			return Quote{}, ErrPage
		}
	} else {
		// The detail page can include cache prices missing from a summary.
		preferDetail := t.Provider == "aliyun" || t.Kind != "chat"
		if preferDetail {
			add(modelPage(t, spec))
		}
		add(PricePage(t.Provider))
		if !preferDetail {
			add(modelPage(t, spec))
		}
		if spec.ID == t.Name {
			add(spec.Source)
		}
	}
	if len(queue) == 0 {
		return Quote{}, ErrUnavailable
	}
	last := ErrNetwork
	for i := 0; i < len(queue); i++ {
		if ctx.Err() != nil {
			return Quote{}, ErrNetwork
		}
		source := queue[i]
		fetch, cancel := context.WithTimeout(ctx, 10*time.Second)
		raw, err := read(fetch, source)
		cancel()
		if err != nil {
			continue
		}
		last = ErrEvidence
		doc := parseDocument(raw)
		choices := doc.prices(t)
		if len(choices) > 0 {
			if extract != nil {
				// One model call at most for all page candidates. Never retry a
				// chargeable request just because it rejected an ambiguous table.
				return selectPrice(ctx, t, source, choices, extract)
			}
			if q, ok := inputPrice(source, choices); ok {
				return q, nil
			}
		}
		if page == "" && len(queue) < 4 {
			base, _ := url.Parse(source)
			for _, link := range doc.links {
				if len(queue) >= 4 {
					break
				}
				dest, err := base.Parse(link)
				if err == nil && (strings.EqualFold(path.Base(dest.Path), t.Name) ||
					strings.EqualFold(path.Base(dest.Path), strings.ReplaceAll(t.Name, ".", "-"))) {
					add(dest.String())
				}
			}
		}
	}
	return Quote{}, last
}
