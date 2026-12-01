# tools.lmorchard.com — Specification

A personal tools clearinghouse, static site generator, and in-browser widget workshop.

Inspired by [tools.simonwillison.net](https://tools.simonwillison.net/), this project combines:
1. **An in-browser widget workbench**: A home for standalone, single-file HTML/JS widgets (calculators, audio toys, visualizers, SVG generators, parsers) that can be opened and used directly in any web browser.
2. **A unified catalog**: An automated compiler that merges local widgets with personal tools bookmarked in [Linkding](https://linkding.link/) under the tag `tools.lmorchard.com`.
3. **A zero-ceremony static outpost**: Emits clean HTML, static assets, and an optional Pagefind client-side search index, ready for S3/CloudFront or homelab hosting.

---

## 1. Why this exists

Scattered across GitHub checkouts, single-file gists, Observable notebooks, CodePens, and blog posts are dozens of small, useful personal tools. Without a centralized clearinghouse:
- Standalone HTML/JS widgets feel too small to justify their own repositories, so they get lost in scratch directories.
- External tools (CLI programs, Go binaries, Python packages) lack a single browsable index.
- A frictionless home for browser-runnable widgets lowers activation energy, encouraging more small, playful, prompt-driven and hand-crafted tools.

---

## 2. Core Architecture & Data Model

### Principles
1. **Single Repo, Dual Purpose**: The repository hosts both the compiler (SSG) and the in-browser widget source files.
2. **Collect & Curate with Linkding**: Linkding is the bookmark and editorial source of truth. Tagging any bookmark with `tools.lmorchard.com` enters it into the catalog.
3. **Local Widgets Stand Alone**: Every file in `tools/` is a valid, standalone web page that works by double-clicking it or serving it statically. No build step or framework required.
4. **Linkding Enriches Local Tools**: If a Linkding bookmark points to `https://tools.lmorchard.com/<slug>`, its tags, notes, and curated description merge into and override the local HTML file's extracted metadata.

### Directory Layout

```text
tools.lmorchard.com/
├── cmd/
│   └── ssg/                    # Main compiler entrypoint
│       └── main.go
├── internal/
│   ├── config/                 # Env / flag configuration resolver
│   ├── linkding/               # Linkding API client (read-only)
│   ├── localtools/             # Local HTML widget scanner & metadata parser
│   └── site/                   # Template execution, asset copy, page generation
├── tools/                      # The widget workbench
│   ├── week-progress.html      # Served at /week-progress (or /week-progress.html)
│   └── svg-fiddler.html
├── static/                     # Global assets (CSS, JS, favicon)
├── templates/                  # Go html/template layouts (index, item, tag)
├── docs/
│   └── SPEC.md
├── Makefile
├── go.mod
└── go.sum
```

---

## 3. Tool Kinds & Ingestion

Every catalog entry has a derived `Kind`:

| Kind | Source | Description | Badge / Icon |
|---|---|---|---|
| `widget` | Local `tools/*.html` | Hosted directly on `tools.lmorchard.com`. Runs client-side in the browser. | `[In-Browser Widget]` |
| `repo` | External Linkding bookmark | Links to a repository (GitHub, GitLab, etc.). | `[Repository]` |
| `cli` | External Linkding bookmark | Tagged `cli` in Linkding; terminal utilities. | `[CLI Tool]` |
| `web` | External Linkding bookmark | Web applications hosted elsewhere (Observable, etc.). | `[Web App]` |
| `external` | External Linkding bookmark | Fallback for other external tool links. | `[External Tool]` |

### Local Widget Parsing
When scanning `tools/`:
- **Slug**: Filename without `.html` (e.g. `week-progress.html` -> `week-progress`).
- **Canonical URL**: `https://tools.lmorchard.com/<slug>`.
- **Title**: Extracted from `<title>...</title>` or first `<h1>`. Falls back to title-cased slug.
- **Description**: Extracted from `<meta name="description" content="...">` or first `<p>`.
- **Created / Modified Date**: Derived from Git commit log if available, falling back to file `mtime`.
- **Tags**: Extracted from `<meta name="keywords" content="...">` (if present).

### Linkding Merging
When querying Linkding for bookmarks with tag `tools.lmorchard.com`:
- **Matching Local URL**: If `bookmark.URL` matches `https://tools.lmorchard.com/<slug>`:
  - Overrides title and description if provided in Linkding.
  - Unions Linkding tags (stripping the filtering tag `tools.lmorchard.com`).
  - Attaches Linkding notes as an editorial note / commentary.
- **External URL**: Becomes an external catalog entry with metadata from Linkding.

---

## 4. Site Outputs

1. **Standalone Widget Pages**:
   - `out/<slug>.html` (and optionally `out/<slug>/index.html` for clean URLs).
   - Verbatim copy of the widget file, ensuring zero dependencies on the SSG at runtime.
2. **Homepage (`/`)**:
   - Header with site intro and feed links.
   - **Recently Added / Updated**: Combined chronological stream.
   - **Filter by Tag**: Instant tag navigation.
   - **Filter by Kind**: In-Browser Widgets vs Repositories vs CLIs.
3. **Tag Pages (`/tag/<tag>/`)**:
   - Grouped tools by topic/domain.
4. **Search**:
   - Optional Pagefind index built over generated pages for fast, zero-maintenance client-side search.
5. **Feed (`/feed.xml`)**:
   - RSS/Atom feed of newly added or updated tools.

---

## 5. Configuration & Precedence

Follows the 4-tier precedence model established in `linkding-wishlist-ssg`:
1. CLI Flags
2. Environment Variables (`TOOLS_*` / `LINKDING_*`)
3. `.env` file
4. Defaults

| Flag | Env Var | Default | Description |
|---|---|---|---|
| `--linkding-url` | `LINKDING_URL` | *(required if fetching)* | Base URL for Linkding instance |
| `--linkding-token` | `LINKDING_TOKEN` | *(required if fetching)* | Linkding API token |
| `--linkding-tag` | `LINKDING_TAG` | `tools.lmorchard.com` | Tag to query from Linkding |
| `--tools-dir` | `TOOLS_DIR` | `./tools` | Directory holding local widgets |
| `--out-dir` | `OUT_DIR` | `./dist` | Destination for static build |
| `--site-url` | `SITE_URL` | `https://tools.lmorchard.com` | Base URL for the site |
| `--offline` | `TOOLS_OFFLINE` | `false` | Build using only local `tools/` (skip Linkding) |

---

## 6. Implementation Stages

- **Stage 1: Foundation**: Go module setup, directory structure, config resolver, local `tools/` scanner and HTML parser.
- **Stage 2: Linkding Client & Merge Engine**: API fetch for tag `tools.lmorchard.com`, URL matching, metadata override and enrichment.
- **Stage 3: Templates & Static Generator**: HTML templates for index, tag list, and static copying of widget pages.
- **Stage 4: Search & Feed**: Pagefind integration and RSS/Atom feed generation.
- **Stage 5: Sample Widgets**: Seed `tools/` with a couple of initial in-browser widgets.
