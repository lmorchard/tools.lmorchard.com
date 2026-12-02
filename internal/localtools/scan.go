package localtools

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/lmorchard/tools.lmorchard.com/internal/model"
)

var (
	reTitle  = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reDesc   = regexp.MustCompile(`(?is)<meta\s+name=["']description["'][^>]*content=["'](.*?)["']`)
	reKw     = regexp.MustCompile(`(?is)<meta\s+name=["']keywords["'][^>]*content=["'](.*?)["']`)
	reAuthor = regexp.MustCompile(`(?is)<meta\s+name=["']author["'][^>]*content=["'](.*?)["']`)
	reH1     = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	rePara   = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	reStrip  = regexp.MustCompile(`(?s)<[^>]*>`)
	reSpace  = regexp.MustCompile(`\s+`)
)

// Scan walks dir and returns one Tool per hosted widget.
//
// Two shapes are recognized:
//   - tools/name.html          -> slug "name"
//   - tools/name/index.html    -> slug "name" (multi-file widget, assets beside it)
//
// Everything else under dir is ignored, so a widget directory may hold images,
// JS modules, or notes without confusing the scanner.
func Scan(dir, siteURL string) ([]model.Tool, error) {
	var tools []model.Tool
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".html") {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		slug, isIndex := slugFor(rel)
		if slug == "" {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		t := model.Tool{
			Slug:     slug,
			Title:    titleOf(string(body), slug),
			Tags:     tagList(string(body)),
			URL:      entryURL(siteURL, slug, isIndex),
			Kind:     model.KindWidget,
			Hosted:   true,
			Source:   "local",
			FilePath: filepath.ToSlash(rel),
			Body:     body,
			Date:     info.ModTime(),
		}
		t.Description = descriptionOf(string(body))
		tools = append(tools, t)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(tools, func(i, j int) bool { return tools[i].Slug < tools[j].Slug })
	return tools, nil
}

// slugFor maps a tools-relative path to a slug. isIndex reports whether the
// widget is served from a directory.
func slugFor(rel string) (slug string, isIndex bool) {
	rel = filepath.ToSlash(rel)
	base := filepath.Base(rel)
	dir := filepath.Dir(rel)
	if strings.EqualFold(base, "index.html") {
		if dir == "." {
			return "", false // a stray root index.html is not a widget
		}
		return slugify(filepath.Base(dir)), true
	}
	return slugify(strings.TrimSuffix(base, filepath.Ext(base))), false
}

func entryURL(siteURL, slug string, isIndex bool) string {
	// Every widget is emitted as <slug>/index.html, so the canonical URL is
	// always the directory form regardless of how the source was arranged.
	return siteURL + "/" + slug + "/"
}

// NormalizeURL makes two representations of the same entry comparable: scheme
// and host lowercased, trailing slash and trailing ".html" removed.
func NormalizeURL(u string) string {
	u = strings.TrimSpace(u)
	if i := strings.Index(u, "://"); i >= 0 {
		scheme := strings.ToLower(u[:i])
		rest := u[i+3:]
		if j := strings.Index(rest, "/"); j >= 0 {
			u = scheme + "://" + strings.ToLower(rest[:j]) + rest[j:]
		} else {
			u = scheme + "://" + strings.ToLower(rest)
		}
	}
	u = strings.TrimRight(u, "/")
	u = strings.TrimSuffix(u, ".html")
	return u
}

func titleOf(html, slug string) string {
	if m := reTitle.FindStringSubmatch(html); len(m) > 1 {
		if s := clean(m[1]); s != "" {
			return s
		}
	}
	if m := reH1.FindStringSubmatch(html); len(m) > 1 {
		if s := clean(m[1]); s != "" {
			return s
		}
	}
	return titleCase(strings.ReplaceAll(slug, "-", " "))
}

func titleCase(s string) string {
	parts := strings.Fields(s)
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, " ")
}

func descriptionOf(html string) string {
	if m := reDesc.FindStringSubmatch(html); len(m) > 1 {
		return clean(m[1])
	}
	if m := rePara.FindStringSubmatch(html); len(m) > 1 {
		s := clean(m[1])
		if len(s) > 240 {
			s = strings.TrimSpace(s[:237]) + "..."
		}
		return s
	}
	return ""
}

func tagList(html string) []string {
	m := reKw.FindStringSubmatch(html)
	if len(m) < 2 {
		return nil
	}
	var out []string
	for _, part := range strings.Split(m[1], ",") {
		if s := slugify(strings.TrimSpace(part)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func clean(s string) string {
	s = reStrip.ReplaceAllString(s, " ")
	s = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'").Replace(s)
	return strings.TrimSpace(reSpace.ReplaceAllString(s, " "))
}

// slugify lowercases and reduces a string to filesystem- and URL-safe characters.
func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || r == ' ' || r == '.' || r == '/':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// Slug is exported for reuse by the site package when building tag paths.
func Slug(s string) string { return slugify(s) }

// TouchDate is a helper for tests and for callers that need a stable zero value.
func TouchDate(t time.Time) time.Time { return t }
