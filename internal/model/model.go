package model

import "time"

// Kind classifies where a catalog entry lives and how it runs.
type Kind string

const (
	KindWidget   Kind = "widget"   // hosted here, runs in the browser
	KindRepo     Kind = "repo"     // links to a source repository
	KindCLI      Kind = "cli"      // command-line utility
	KindWeb      Kind = "web"      // web app hosted elsewhere
	KindExternal Kind = "external" // anything else
)

// Label is the human-facing badge text.
func (k Kind) Label() string {
	switch k {
	case KindWidget:
		return "In-Browser Widget"
	case KindRepo:
		return "Repository"
	case KindCLI:
		return "CLI Tool"
	case KindWeb:
		return "Web App"
	default:
		return "External Tool"
	}
}

// Tool is one catalog entry, after local scan and Linkding merge.
type Tool struct {
	Slug        string
	Title       string
	Description string
	URL         string // absolute URL the entry links to
	Kind        Kind
	Tags        []string
	Note        string    // editorial commentary from Linkding notes
	Date        time.Time // added/updated timestamp used for ordering
	Hosted      bool      // true when the widget lives in this repo
	Source      string    // "local", "linkding", or "local+linkding"
	// FilePath is the on-disk widget path, relative to ToolsDir.
	FilePath string
	// Body is the widget HTML, populated for hosted entries so the build
	// can write it out without a second pass over the filesystem.
	Body []byte
}

// Fingerprint key used to match a Linkding bookmark to a hosted widget.
func (t *Tool) MatchKey() string { return t.URL }
