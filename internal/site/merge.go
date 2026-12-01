package site

import (
	"sort"
	"strings"

	"github.com/lmorchard/tools.lmorchard.com/internal/linkding"
	"github.com/lmorchard/tools.lmorchard.com/internal/localtools"
	"github.com/lmorchard/tools.lmorchard.com/internal/model"
)

// catalogTag is stripped from merged tags; it selects entries, it does not
// describe them.
const catalogTag = "tools.lmorchard.com"

// Merge folds Linkding bookmarks into the locally scanned widgets.
//
// A bookmark whose URL matches a hosted widget enriches that widget: it can
// override title and description, contribute tags, and attach an editorial
// note. A bookmark that matches nothing becomes an external catalog entry.
// Hosted widgets always survive, so the build stands even when Linkding is
// down or absent.
func Merge(local []model.Tool, marks []linkding.Bookmark) []model.Tool {
	byKey := make(map[string]int, len(local))
	out := make([]model.Tool, len(local))
	copy(out, local)
	for i, t := range out {
		byKey[localtools.NormalizeURL(t.URL)] = i
	}

	for _, b := range marks {
		key := localtools.NormalizeURL(b.URL)
		tags := describeTags(b.TagNames)

		if i, ok := byKey[key]; ok {
			t := &out[i]
			if s := strings.TrimSpace(b.Title); s != "" {
				t.Title = s
			}
			if s := strings.TrimSpace(b.Description); s != "" {
				t.Description = s
			}
			t.Tags = union(t.Tags, tags)
			if s := strings.TrimSpace(b.Notes); s != "" {
				t.Note = s
			}
			if d, ok := linkding.ParseDate(firstNonEmpty(b.DateAdded, b.DateMod)); ok && d.After(t.Date) {
				t.Date = d
			}
			t.Source = "local+linkding"
			continue
		}

		// No hosted widget: this is an external tool.
		t := model.Tool{
			Slug:        localtools.Slug(slugFromURL(b.URL, b.Title)),
			Title:       strings.TrimSpace(b.Title),
			Description: strings.TrimSpace(b.Description),
			URL:         b.URL,
			Tags:        tags,
			Note:        strings.TrimSpace(b.Notes),
			Kind:        classify(b),
			Source:      "linkding",
		}
		if t.Title == "" {
			t.Title = t.Slug
		}
		if d, ok := linkding.ParseDate(firstNonEmpty(b.DateAdded, b.DateMod)); ok {
			t.Date = d
		}
		out = append(out, t)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.After(out[j].Date)
		}
		return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
	})
	return out
}

// classify picks a Kind for an external bookmark from its host and tags.
func classify(b linkding.Bookmark) model.Kind {
	for _, t := range b.TagNames {
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "cli":
			return model.KindCLI
		case "web", "webapp":
			return model.KindWeb
		}
	}
	host := strings.ToLower(hostOf(b.URL))
	switch {
	case strings.Contains(host, "github.com"), strings.Contains(host, "gitlab.com"),
		strings.Contains(host, "codeberg.org"), strings.Contains(host, "sr.ht"):
		return model.KindRepo
	case strings.Contains(host, "observablehq.com"), strings.Contains(host, "codepen.io"),
		strings.Contains(host, "jsfiddle.net"), strings.Contains(host, "stackblitz.com"):
		return model.KindWeb
	}
	return model.KindExternal
}

func describeTags(names []string) []string {
	var out []string
	for _, n := range names {
		s := localtools.Slug(n)
		if s == "" || s == localtools.Slug(catalogTag) {
			continue
		}
		out = append(out, s)
	}
	return out
}

func union(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	var out []string
	for _, s := range append(append([]string{}, a...), b...) {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func hostOf(u string) string {
	if i := strings.Index(u, "://"); i >= 0 {
		rest := u[i+3:]
		if j := strings.IndexAny(rest, "/?#"); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	return u
}

func slugFromURL(u, title string) string {
	if s := localtools.Slug(title); s != "" {
		return s
	}
	h := hostOf(u)
	if i := strings.IndexAny(h, "."); i > 0 {
		h = h[:i]
	}
	return localtools.Slug(h + "-" + strings.TrimPrefix(u, "https://"))
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
