package config

import (
	"flag"
	"log"
	"os"
	"strings"
)

// Config holds resolved build settings.
//
// Precedence, highest first: explicit CLI flag > environment variable > .env
// file > built-in default. Every key below is declared once in flagKeys so the
// flag name, env name, and .env name cannot drift apart.
type Config struct {
	LinkdingURL   string
	LinkdingToken string
	Tag           string
	ToolsDir      string
	OutDir        string
	SiteURL       string
	EnvFile       string
	Offline       bool
	Verbose       bool
}

// flagKeys maps a Config field to its flag name. The env var is derived from
// the same key: "linkding-url" -> TOOLS_LINKDING_URL.
const (
	keyLinkdingURL   = "linkding-url"
	keyLinkdingToken = "linkding-token"
	keyTag           = "linkding-tag"
	keyToolsDir      = "tools-dir"
	keyOutDir        = "out-dir"
	keySiteURL       = "site-url"
	keyEnvFile       = "env-file"
	keyOffline       = "offline"
	keyVerbose       = "verbose"
)

// Defaults used when no flag, env var, or .env entry supplies a value.
const (
	defTag      = "tools.lmorchard.com"
	defToolsDir = "tools"
	defOutDir   = "dist"
	defSiteURL  = "https://tools.lmorchard.com"
	defEnvFile  = ".env"
)

// Load resolves configuration from args, the process environment, and an
// optional .env file. The .env path itself may be overridden by TOOLS_ENV_FILE
// so a caller can point at a different file without editing the default.
func Load(args []string) (*Config, error) {
	fs := flag.NewFlagSet("tools-ssg", flag.ContinueOnError)
	fs.String(keyLinkdingURL, "", "Linkding base URL")
	fs.String(keyLinkdingToken, "", "Linkding API token")
	fs.String(keyTag, defTag, "Linkding tag selecting catalog entries")
	fs.String(keyToolsDir, defToolsDir, "Directory of local in-browser widgets")
	fs.String(keyOutDir, defOutDir, "Build output directory")
	fs.String(keySiteURL, defSiteURL, "Public base URL")
	fs.String(keyEnvFile, defEnvFile, "Path to the .env file")
	fs.Bool(keyOffline, false, "Skip Linkding; build from local widgets only")
	fs.Bool(keyVerbose, false, "Verbose logging")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	warn := func(msg string) { log.Printf("config: %s", msg) }
	envFile := envFileFor(fs)
	fileValues, err := LoadEnv(envFile)
	if err != nil {
		return nil, err
	}

	r := NewResolver(fs, os.LookupEnv, fileValues, warn)
	return &Config{
		LinkdingURL:   strings.TrimRight(r.String(keyLinkdingURL), "/"),
		LinkdingToken: r.String(keyLinkdingToken),
		Tag:           r.String(keyTag),
		ToolsDir:      r.String(keyToolsDir),
		OutDir:        r.String(keyOutDir),
		SiteURL:       strings.TrimRight(r.String(keySiteURL), "/"),
		EnvFile:       envFile,
		Offline:       r.Bool(keyOffline),
		Verbose:       r.Bool(keyVerbose),
	}, nil
}

// NeedsLinkding reports whether a fetch is both wanted and possible.
func (c *Config) NeedsLinkding() bool {
	return !c.Offline && c.LinkdingURL != "" && c.LinkdingToken != ""
}

// envFileFor picks the .env path before the resolver exists, so the file can
// be read for everything else. An explicit flag beats the environment, which
// beats the built-in default.
func envFileFor(fs *flag.FlagSet) string {
	set := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == keyEnvFile {
			set = true
		}
	})
	if set {
		return fs.Lookup(keyEnvFile).Value.String()
	}
	if v, ok := os.LookupEnv(EnvName(keyEnvFile)); ok && v != "" {
		return v
	}
	return defEnvFile
}
