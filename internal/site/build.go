package site

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	texttmpl "text/template"
	"time"

	"github.com/lmorchard/tools.lmorchard.com/internal/config"
	"github.com/lmorchard/tools.lmorchard.com/internal/localtools"
	"github.com/lmorchard/tools.lmorchard.com/internal/model"

	design "github.com/lmorchard/outpost-design"
)

// Page is the view model handed to the templates.
type Page struct {
	SiteURL     string
	Title       string
	Heading     string
	Description string
	Tools       []model.Tool
	Tags        []TagCount
	Kinds       []KindCount
	FilterTag   string
	FilterKind  string
	Generated   time.Time
	DesignCSS   template.CSS
	DesignJS    template.JS
}

// TagCount is a tag with the number of entries carrying it.
type TagCount struct {
	Tag   string
	Count int
}

// KindCount is a kind with the number of entries of it.
type KindCount struct {
	Kind  model.Kind
	Label string
	Count int
}

// Build renders the catalog and copies hosted widgets into outDir.
func Build(cfg *config.Config, tools []model.Tool) error {
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return err
	}

	// Hosted widgets are copied verbatim so each URL keeps working with no
	// dependency on the generator at runtime. Every widget lands as
	// <slug>/index.html, single-file or not, so an extensionless URL resolves
	// on any static host without a rewrite rule.
	for _, t := range tools {
		if !t.Hosted {
			continue
		}
		dest := filepath.Join(cfg.OutDir, t.Slug, "index.html")
		if err := writeFile(dest, t.Body); err != nil {
			return err
		}
		if err := copySidecars(cfg, t); err != nil {
			return err
		}
	}

	tmpl, err := template.New("").Funcs(funcs).ParseFS(templateFS, "templates/index.tmpl")
	if err != nil {
		return err
	}
	// The feed is XML. html/template would rewrite its URLs and attributes, so
	// it gets text/template with the same funcs.
	feedTmpl, err := texttmpl.New("feed").Funcs(funcs).ParseFS(templateFS, "templates/feed.tmpl")
	if err != nil {
		return err
	}

	base := Page{
		SiteURL:   cfg.SiteURL,
		Tags:      tagCounts(tools),
		Kinds:     kindCounts(tools),
		Generated: time.Now().UTC(),
		DesignCSS: design.CSS(),
		DesignJS:  design.MazeJS(),
	}

	index := base
	index.Title = "tools.lmorchard.com"
	index.Heading = "tools.lmorchard.com"
	index.Description = "Small tools built by Les Orchard — in-browser widgets and links to everything else."
	index.Tools = tools
	if err := render(tmpl, "index.tmpl", filepath.Join(cfg.OutDir, "index.html"), index); err != nil {
		return err
	}

	for _, tc := range base.Tags {
		page := base
		page.Title = tc.Tag + " — tools.lmorchard.com"
		page.Heading = tc.Tag
		page.Description = fmt.Sprintf("%d tool(s) tagged %s.", tc.Count, tc.Tag)
		page.FilterTag = tc.Tag
		page.Tools = filterTag(tools, tc.Tag)
		dest := filepath.Join(cfg.OutDir, "tag", tc.Tag, "index.html")
		if err := render(tmpl, "index.tmpl", dest, page); err != nil {
			return err
		}
	}

	for _, kc := range base.Kinds {
		page := base
		page.Title = string(kc.Kind) + " — tools.lmorchard.com"
		page.Heading = kc.Label
		page.Description = fmt.Sprintf("%d %s entries.", kc.Count, kc.Label)
		page.FilterKind = string(kc.Kind)
		page.Tools = filterKind(tools, kc.Kind)
		dest := filepath.Join(cfg.OutDir, "kind", string(kc.Kind), "index.html")
		if err := render(tmpl, "index.tmpl", dest, page); err != nil {
			return err
		}
	}

	feed := base
	feed.Title = index.Title
	feed.Heading = index.Heading
	feed.Description = index.Description
	feed.Tools = tools
	if len(feed.Tools) > 30 {
		feed.Tools = feed.Tools[:30]
	}
	if err := renderText(feedTmpl, "feed.tmpl", filepath.Join(cfg.OutDir, "feed.xml"), feed); err != nil {
		return err
	}

	return copyStatic(cfg.OutDir)
}

var funcs = template.FuncMap{
	"date": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format("2 Jan 2006")
	},
	"rfc3339":      func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	"host":         hostOf,
	"lower":        strings.ToLower,
	"kindtag":      func(k model.Kind) string { return string(k) },
	"outpostNav":   design.OutpostNav,
	"siteBranding": design.SiteBranding,
	"favicon":      design.FaviconHTML,
}

func render(tmpl *template.Template, name, dest string, data any) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return writeFile(dest, buf.Bytes())
}

// copySidecars copies a directory widget's supporting files (dictionary JSON,
// images, extra modules) beside its index.html. Single-file widgets have
// nothing to copy.
func copySidecars(cfg *config.Config, t model.Tool) error {
	dir := filepath.Dir(t.FilePath)
	if dir == "." {
		return nil
	}
	src := filepath.Join(cfg.ToolsDir, filepath.FromSlash(dir))
	destDir := filepath.Join(cfg.OutDir, t.Slug)

	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if filepath.ToSlash(rel) == "index.html" {
			return nil // already written from the parsed body
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return writeFile(filepath.Join(destDir, rel), body)
	})
}

func renderText(tmpl *texttmpl.Template, name, dest string, data any) error {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return writeFile(dest, buf.Bytes())
}

func writeFile(dest string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o644)
}

func tagCounts(tools []model.Tool) []TagCount {
	counts := map[string]int{}
	for _, t := range tools {
		for _, tag := range t.Tags {
			counts[tag]++
		}
	}
	out := make([]TagCount, 0, len(counts))
	for tag, n := range counts {
		out = append(out, TagCount{Tag: tag, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Tag < out[j].Tag
	})
	return out
}

func kindCounts(tools []model.Tool) []KindCount {
	order := []model.Kind{model.KindWidget, model.KindRepo, model.KindCLI, model.KindWeb, model.KindExternal}
	counts := map[model.Kind]int{}
	for _, t := range tools {
		counts[t.Kind]++
	}
	var out []KindCount
	for _, k := range order {
		if counts[k] > 0 {
			out = append(out, KindCount{Kind: k, Label: k.Label(), Count: counts[k]})
		}
	}
	return out
}

func filterTag(tools []model.Tool, tag string) []model.Tool {
	var out []model.Tool
	for _, t := range tools {
		for _, have := range t.Tags {
			if have == tag {
				out = append(out, t)
				break
			}
		}
	}
	return out
}

func filterKind(tools []model.Tool, kind model.Kind) []model.Tool {
	var out []model.Tool
	for _, t := range tools {
		if t.Kind == kind {
			out = append(out, t)
		}
	}
	return out
}

func copyStatic(outDir string) error {
	entries, err := fs.ReadDir(staticFS, "static")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		body, err := fs.ReadFile(staticFS, "static/"+e.Name())
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(outDir, e.Name()), body); err != nil {
			return err
		}
	}
	return nil
}

// Guard against the merge package's normalization drifting away from the
// scanner's; both must agree or widget enrichment silently stops working.
var _ = localtools.NormalizeURL
