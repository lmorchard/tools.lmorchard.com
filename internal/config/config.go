package config

import (
	"bufio"
	"flag"
	"os"
	"strings"
)

// Config holds resolved build settings.
//
// Precedence, highest first: CLI flag > environment variable > .env file >
// built-in default. Every field below is wired so that the flag's default is
// already the env/.env/default resolution, which gets us that ordering for free.
type Config struct {
	LinkdingURL   string
	LinkdingToken string
	Tag           string
	ToolsDir      string
	OutDir        string
	SiteURL       string
	Offline       bool
	Verbose       bool
}

// Load resolves configuration from args, the environment, and ./.env.
func Load(args []string) (*Config, error) {
	dotenv := readDotenv(".env")

	get := func(key, def string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		if v := dotenv[key]; v != "" {
			return v
		}
		return def
	}

	fs := flag.NewFlagSet("tools-ssg", flag.ContinueOnError)
	url := fs.String("linkding-url", get("LINKDING_URL", ""), "Linkding base URL")
	token := fs.String("linkding-token", get("LINKDING_TOKEN", ""), "Linkding API token")
	tag := fs.String("linkding-tag", get("LINKDING_TAG", "tools.lmorchard.com"), "Linkding tag selecting catalog entries")
	toolsDir := fs.String("tools-dir", get("TOOLS_DIR", "tools"), "Directory of local in-browser widgets")
	outDir := fs.String("out-dir", get("OUT_DIR", "dist"), "Build output directory")
	siteURL := fs.String("site-url", get("SITE_URL", "https://tools.lmorchard.com"), "Public base URL")
	offline := fs.Bool("offline", get("TOOLS_OFFLINE", "false") == "true", "Skip Linkding; build from local widgets only")
	verbose := fs.Bool("v", get("TOOLS_VERBOSE", "false") == "true", "Verbose logging")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	return &Config{
		LinkdingURL:   strings.TrimRight(*url, "/"),
		LinkdingToken: *token,
		Tag:           *tag,
		ToolsDir:      *toolsDir,
		OutDir:        *outDir,
		SiteURL:       strings.TrimRight(*siteURL, "/"),
		Offline:       *offline,
		Verbose:       *verbose,
	}, nil
}

// NeedsLinkding reports whether a fetch is both wanted and possible.
func (c *Config) NeedsLinkding() bool {
	return !c.Offline && c.LinkdingURL != "" && c.LinkdingToken != ""
}

func readDotenv(path string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		out[k] = v
	}
	return out
}
