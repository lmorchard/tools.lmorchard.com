# tools.lmorchard.com

A clearinghouse, static site generator, and in-browser widget workshop for tools built by [Les Orchard](https://lmorchard.com).

Inspired by [tools.simonwillison.net](https://tools.simonwillison.net/).

## Key Concepts

- **Workbench for in-browser tools**: Drop standalone HTML/JS files in `tools/` (e.g. `tools/week-progress.html`). They are immediately served at `/week-progress`.
- **Linkding Integration**: Bookmarks in Linkding tagged `tools.lmorchard.com` are compiled into the index.
  - Bookmarks matching `https://tools.lmorchard.com/<slug>` enrich and override the local widget's metadata.
  - External bookmarks (GitHub repos, CLI tools, web apps) become catalog entries.
- **Fail-open & Offline mode**: The generator runs completely offline without Linkding, compiling just the local `tools/` directory when credentials are not supplied.

For the full architectural specification, see [docs/SPEC.md](docs/SPEC.md).
